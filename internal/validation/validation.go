package validation

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/golang-api-template/internal/errorx"
)

func GetValidationErrors(err error) error {
	var ve validator.ValidationErrors

	// Vemos si el error viene de la validación, y si no, devolvemos un error alternativo
	// errors.As chequea que al menos un error de la cadena de errores de 'err' sea del mismo tipo y devuelve un bool acorde. Además, lo copia a &ve
	if !errors.As(err, &ve) {
		return errorx.BadRequestError
	}

	formattedErrorMap := make(map[string]string, len(ve))
	for _, fieldError := range ve {
		formattedErrorMap[strings.ToLower(fieldError.Field())] = formatFieldError(fieldError)
	}

	return errorx.NewFieldsError(formattedErrorMap)
}

func formatFieldError(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "email":
		return "El formato del correo electrónico introducido es inválido"
	case "min":
		return "La longitud mínima del campo es de " + fieldError.Param() + " caracteres"
	case "max":
		return "Se excedió la longitud máxima del campo de " + fieldError.Param() + " caracteres"
	case "safe_password":
		return "La contraseña no cumple con los requisitos de seguridad (Que mida entre 12 y 30 caracteres y que contenga al menos una letra mayuscula, una minúscula, un número y un carácter especial (!,@,#,$,%,&,*,_, o -) sin contar las comas)"
	default:
		return "El formato del dato introducido es inválido"
	}
}

func RegisterCustomValidationTags() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("safe_password", isPasswordSafe)
	}
}

// Si la contraseña es segura, err = nil. Si no, err especifica la razón por la cual no lo es.
func isPasswordSafe(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	var hasAppropiateLength, hasANumber, hasAnUppercase, hasALowercase, hasASpecialCharacter bool
	passwordLength := len(password)
	hasAppropiateLength = passwordLength >= 12 && passwordLength <= 30
	hasANumber = strings.ContainsFunc(password, func(r rune) bool {
		return r >= '0' && r <= '9'
	})
	hasAnUppercase = strings.ContainsFunc(password, func(r rune) bool {
		return r >= 'A' && r <= 'Z'
	})
	hasALowercase = strings.ContainsFunc(password, func(r rune) bool {
		return r >= 'a' && r <= 'z'
	})
	hasASpecialCharacter = strings.ContainsAny(password, "!@#$%&*_-")

	return hasAppropiateLength && hasANumber && hasAnUppercase && hasALowercase && hasASpecialCharacter
}
