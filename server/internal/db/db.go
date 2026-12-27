package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/nantapop-kj/coco-ai/server/internal/config"
	"github.com/nantapop-kj/coco-ai/server/internal/logger"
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

	if err := waitReady(ctx, conn, cfg.Database, cfg.ConnectTimeout); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return conn, nil
}

func waitReady(ctx context.Context, conn *sql.DB, database string, timeout time.Duration) error {
	msg := "failed to connect to database:" + database

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		pctx, pcancel := context.WithTimeout(ctx, pingTimeout)
		err := conn.PingContext(pctx)
		pcancel()
		if err == nil {
			return nil
		}

		logger.Failed(msg, nil)

		select {
		case <-ctx.Done():
			return fmt.Errorf("%s: %w", msg, rootCause(err))
		case <-time.After(retryInterval):
		}
	}
}

func rootCause(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return errors.New(pgErr.Message)
	}

	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Err != nil {
		return opErr.Err
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("timeout")
	}

	return err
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
