package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/julienschmidt/httprouter"
	"greenlight.kotbarsik96.net/internal/validator"
)

type envelope map[string]any

func (app *application) readIdParam(r *http.Request) (int64, error) {
	params := httprouter.ParamsFromContext(r.Context())

	id, err := strconv.ParseInt(params.ByName("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, err
	}
	return id, nil
}

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}

	js = append(js, '\n')

	maps.Copy(w.Header(), headers)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)

	return nil
}

// dst - pointer, в значение которого будет прочитан JSON
func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	// ограничить размер тела входящего запроса размером 1 МБ
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	dec := json.NewDecoder(r.Body)
	// запретить неизвестные поля
	dec.DisallowUnknownFields()

	err := dec.Decode(dst)
	if err != nil {
		var syntaxError *json.SyntaxError
		var unmarshalTypeError *json.UnmarshalTypeError
		var invalidUnmarshalError *json.InvalidUnmarshalError
		var maxBytesError *http.MaxBytesError

		switch {

		case errors.As(err, &syntaxError):
			return fmt.Errorf("запрос содержит некорректно сформированный JSON (на символе %d)", syntaxError.Offset)

		case errors.Is(err, io.ErrUnexpectedEOF):
			return fmt.Errorf("запрос содержит некорректно сформированный JSON")

		case errors.As(err, &unmarshalTypeError):
			if unmarshalTypeError.Field != "" {
				return fmt.Errorf("запрос содержит некорректный тип поля JSON для %q", unmarshalTypeError.Field)
			}
			return fmt.Errorf("запрос содержит некорректный тип поля JSON (на символе %d)", unmarshalTypeError.Offset)

		case errors.Is(err, io.EOF):
			return errors.New("не передано тело запроса")

		// происходит, если передать в Decode что-то кроме non-nil pointer'а
		case errors.As(err, &invalidUnmarshalError):
			panic(err)

		case strings.HasPrefix(err.Error(), "json: unknown field"):
			return fmt.Errorf("поле %s не поддерживается", strings.TrimPrefix(err.Error(), "json: unknown field"))

		case errors.As(err, &maxBytesError):
			return fmt.Errorf("размер тела запроса превышает максимально допустимый (%d байт)", maxBytesError.Limit)

		default:
			return err
		}
	}

	// попытаться в пустой struct декодировать значение, чтобы удостовериться, что тело запроса полностью прочитано. Если нет - ошибка io.EOF даст понять, что в запросе более одного JSON объекта
	err = dec.Decode(&struct{}{})
	if !errors.Is(err, io.EOF) {
		return errors.New("запрос содержит более одного JSON")
	}

	return nil
}

func (app *application) readString(qs url.Values, key string, defaultValue string) string {
	s := qs.Get(key)
	if s == "" {
		return defaultValue
	}

	return s
}

func (app *application) readCSV(qs url.Values, key string, defaultValue []string) []string {
	csv := qs.Get(key)

	if csv == "" {
		return defaultValue
	}

	return strings.Split(csv, ",")
}

func (app *application) readInt(qs url.Values, key string, defaultValue int, v *validator.Validator) int {
	s := qs.Get(key)

	if s == "" {
		return defaultValue
	}

	i, err := strconv.Atoi(s)
	if err != nil {
		v.AddError(key, fmt.Sprintf("параметр %s должен быть числом (передано: %s)", key, s))
		return defaultValue
	}

	return i
}

func (app *application) background(fn func()) {
	app.wg.Go(func() {
		defer func() {
			if err := recover(); err != nil {
				app.logger.Error(fmt.Sprintf("%v", err))
			}
		}()

		fn()
	})
}
