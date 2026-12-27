package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/nantapop-kj/coco-ai/server/internal/config"
)

const (
	retryInterval = 2 * time.Second
	pingTimeout   = 3 * time.Second
)

func Connect(ctx context.Context, cfg config.PostgresConfig) (*sql.DB, error) {
	conn, err := sql.Open("pgx", dsn(cfg))
	if err != nil {
		return nil, fmt.Errorf("db: open: %w", err)
	}
	conn.SetMaxOpenConns(20)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxIdleTime(5 * time.Minute)

	if err := waitReady(ctx, conn, cfg.ConnectTimeout); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return conn, nil
}

func waitReady(ctx context.Context, conn *sql.DB, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for attempt := 1; ; attempt++ {
		pctx, pcancel := context.WithTimeout(ctx, pingTimeout)
		err := conn.PingContext(pctx)
		pcancel()
		if err == nil {
			if attempt > 1 {
				log.Printf("db: connected after %d attempts", attempt)
			}
			return nil
		}

		log.Printf("db: not ready (attempt %d): %v", attempt, err)

		select {
		case <-ctx.Done():
			return fmt.Errorf("db: gave up after %s: %w", timeout, err)
		case <-time.After(retryInterval):
		}
	}
}

func dsn(cfg config.PostgresConfig) string {
	q := url.Values{}
	q.Set("sslmode", cfg.SSLMode)
	if cfg.Schema != "" {
		q.Set("search_path", cfg.Schema)
	}

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, cfg.Port),
		Path:     "/" + cfg.Database,
		RawQuery: q.Encode(),
	}

	return u.String()
}
