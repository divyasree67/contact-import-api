package transports

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"unicode"

	"github.com/divyasree67/contact-import-api/handlers"
)

type AreaSectionSecurityHandler interface {
	Handle(c AreaSectionSecurityContext) (int, any)
}

type ErrorResponse struct {
	Message string
}

func MarshalToSnakeCase(response interface{}) (json.RawMessage, error) {
	encoded, err := json.Marshal(toSnakeCaseValue(reflect.ValueOf(response)))
	if err != nil {
		return nil, err
	}
	return encoded, nil
}

func UnmarshalFromSnakeCase(ctx BaseContext, target interface{}) error {
	var data interface{}
	if err := ctx.ParseBody(&data); err != nil {
		return err
	}
	encoded, err := json.Marshal(toPascalCaseKeys(data))
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, target)
}

func MarshalAndReturn(ctx BaseContext, response interface{}) (int, interface{}) {
	_ = ctx
	encoded, err := MarshalToSnakeCase(response)
	if err != nil {
		return TransformError(ctx, err)
	}
	return http.StatusOK, encoded
}

func TransformError(_ BaseContext, err error) (int, interface{}) {
	code := handlers.HTTPStatus(err)
	message := err.Error()
	if code == http.StatusInternalServerError {
		message = "internal server error"
	}

	encoded, marshalErr := MarshalToSnakeCase(ErrorResponse{Message: message})
	if marshalErr != nil {
		return code, nil
	}
	return code, encoded
}

func TransformUnmarshalRequestDataError(ctx BaseContext, err error) (int, interface{}) {
	if err == nil {
		return http.StatusBadRequest, nil
	}
	message := fmt.Sprintf("invalid request body: %s", strings.TrimSpace(err.Error()))
	return TransformError(ctx, handlers.StatusError{Code: http.StatusBadRequest, Message: message})
}

func toSnakeCaseValue(value reflect.Value) interface{} {
	if !value.IsValid() {
		return nil
	}
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return nil
		}
		return toSnakeCaseValue(value.Elem())
	}
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		return toSnakeCaseValue(value.Elem())
	}
	if value.CanInterface() {
		if _, ok := value.Interface().(json.Marshaler); ok {
			return value.Interface()
		}
	}

	switch value.Kind() {
	case reflect.Struct:
		out := map[string]interface{}{}
		valueType := value.Type()
		for i := 0; i < value.NumField(); i++ {
			field := valueType.Field(i)
			if field.PkgPath != "" {
				continue
			}
			fieldValue := value.Field(i)
			if isNilValue(fieldValue) {
				continue
			}
			out[toSnakeCase(field.Name)] = toSnakeCaseValue(fieldValue)
		}
		return out
	case reflect.Slice, reflect.Array:
		out := make([]interface{}, 0, value.Len())
		for i := 0; i < value.Len(); i++ {
			out = append(out, toSnakeCaseValue(value.Index(i)))
		}
		return out
	case reflect.Map:
		out := map[string]interface{}{}
		for _, key := range value.MapKeys() {
			mapValue := value.MapIndex(key)
			if isNilValue(mapValue) {
				continue
			}
			out[fmt.Sprint(key.Interface())] = toSnakeCaseValue(mapValue)
		}
		return out
	default:
		return value.Interface()
	}
}

func toPascalCaseKeys(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		out := map[string]interface{}{}
		for key, item := range typed {
			out[toPascalCase(key)] = toPascalCaseKeys(item)
		}
		return out
	case []interface{}:
		out := make([]interface{}, 0, len(typed))
		for _, item := range typed {
			out = append(out, toPascalCaseKeys(item))
		}
		return out
	default:
		return value
	}
}

func isNilValue(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func toSnakeCase(value string) string {
	var out []rune
	for i, r := range value {
		if i > 0 && unicode.IsUpper(r) {
			out = append(out, '_')
		}
		out = append(out, unicode.ToLower(r))
	}
	return string(out)
}

func toPascalCase(value string) string {
	parts := strings.Split(value, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, "")
}

func IsInvalidJSON(err error) bool {
	return errors.As(err, new(errInvalidJSON))
}
