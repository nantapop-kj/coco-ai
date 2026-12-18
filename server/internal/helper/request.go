package helper

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/nantapop-kj/coco-ai/server/internal/enums"
)

const msgInvalidJSONObject = "request body must be a JSON object"

func ParseJSONObject(body []byte) (map[string]any, error) {
	var obj map[string]any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()

	if err := dec.Decode(&obj); err != nil || obj == nil || dec.More() {
		return nil, BadRequest(enums.ErrInvalidJSON, msgInvalidJSONObject)
	}

	return obj, nil
}

func BindJSON(body []byte, out any) error {
	if err := json.Unmarshal(body, out); err != nil {
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) && te.Field != "" {
			return BadRequest(enums.ErrInvalidRequest, fmt.Sprintf("'%s' must be %s", te.Field, jsonKind(te.Type)))
		}

		return BadRequest(enums.ErrInvalidJSON, msgInvalidJSONObject)
	}

	return Validate(out)
}

func jsonKind(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Slice, reflect.Array:
		return "an array"
	case reflect.Struct, reflect.Map:
		return "an object"
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "a boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return "a number"
	default:
		return "a valid value"
	}
}
