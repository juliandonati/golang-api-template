package errorx

import (
	"errors"
)

type AppError struct {
	StatusCode int               `json:"status_code"`
	Text       string            `json:"text"`
	Fields     map[string]string `json:"fields,omitempty"`
}

func (e *AppError) Error() string {
	return e.Text
}

func (e *AppError) Is(target error) bool {
	var t *AppError
	if !errors.As(target, &t) {
		return false
	}
	return e.StatusCode == t.StatusCode
}

var InternalError = &AppError{StatusCode: 500, Text: "Ha ocurrido un error interno."}
var BadRequestError = &AppError{StatusCode: 400, Text: "Petición inválida"}
var UnauthorizedLoginError = &AppError{StatusCode: 401, Text: "La combinación de nombre y contraseña ingresada no existe"}

func NewAppError(code int, desc string) error {
	return &AppError{StatusCode: code, Text: desc}
}

func NewResourceNotFoundError(desc string) error {
	return NewAppError(404, desc)
}

func NewFieldsError(fields map[string]string) error {
	return &AppError{StatusCode: 400, Text: "Petición inválida, revisa los campos introducidos", Fields: fields}
}
