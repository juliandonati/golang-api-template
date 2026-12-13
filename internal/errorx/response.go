package errorx

// omitempty permite no mostrar el campo fields si no hay ninguna entrada en el mismo
type ErrorResponse struct {
	Error  string             `json:"error"`
	Fields *map[string]string `json:"fields,omitempty"`
}
