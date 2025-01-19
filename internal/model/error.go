package model

import "fmt"

type ErrorResponse struct {
	StatusCode int
	ErrorMsg   string
}

func (er *ErrorResponse) Error() string {
	return fmt.Sprintf("StatusCode[%d], ErrorMessage[%s]", er.StatusCode, er.ErrorMsg)
}
