package errorx

type AppError struct {
	StatusCode int
	Text       string
}

var InternalError = &AppError{StatusCode: 500, Text: "Ha ocurrido un error interno."}

func NewAppError(code int, desc string) error {
	return &AppError{StatusCode: code, Text: desc}
}

func NewResourceNotFoundError(desc string) error {
	return NewAppError(404, desc)
}

func (ae *AppError) Error() string {
	return ae.Text
}
