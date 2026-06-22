package models

type CommonResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

type BaseResponse struct {
	CommonResponse
	Response interface{} `json:"response"`
}
