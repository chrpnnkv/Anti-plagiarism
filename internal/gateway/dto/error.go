package dto

// ErrorResponse описывает структуру ошибки
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail содержит код и сообщение об ошибке
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
