package validation

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/golang-api-template/internal/errorx"
)

func FormatValidationErrors(err error) *errorx.ErrorResponse {
	var ve validator.ValidationErrors

	// Vemos si el error viene de la validación, y si no, devolvemos un error alternativo
	// errors.As chequea que al menos un error de la cadena de errores de 'err' sea del mismo tipo y devuelve un bool acorde. Además, lo copia a &ve
	if !errors.As(err, &ve) {
		return &errorx.ErrorResponse{Error: "JSON inválido"}
	}

	formattedErrorMap := make(map[string]string, len(ve))
	for _, fieldError := range ve {
		formattedErrorMap[strings.ToLower(fieldError.Field())] = formatFieldError(fieldError)
	}

	return &errorx.ErrorResponse{Error: "Datos inválidos", Fields: &formattedErrorMap}
}

func formatFieldError(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "email":
		return "El formato del correo electrónico introducido es inválido"
	case "min":
		return "La longitud mínima del campo es de " + fieldError.Param() + " caracteres"
	case "max":
		return "Se excedió la longitud máxima del campo de " + fieldError.Param() + " caracteres"
	default:
		return "El formato del dato introducido es inválido"
	}
}
