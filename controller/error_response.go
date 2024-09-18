package controller

type ErrorResponse struct {
	Message string `json:"message"`
	Code    int64  `json:"code"`
}
