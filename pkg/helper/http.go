package helper

import (
	"context"
	"io"
	"net/http"

	"github.com/ariefsn/cadel/pkg/constant"
	"github.com/ariefsn/cadel/pkg/models"
)

type Http struct {
	Method  string
	Url     string
	Payload io.Reader
	Headers map[string]string
}

func (h *Http) Send() (*http.Response, error) {
	req, err := http.NewRequest(h.Method, h.Url, h.Payload)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Accept", "application/json")

	for k, v := range h.Headers {
		req.Header.Add(k, v)
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func ResponseJson(w http.ResponseWriter, data models.ResponseModel, statusCode ...int) {
	_statusCode := http.StatusOK

	if len(statusCode) > 0 {
		_statusCode = statusCode[0]
	}

	w.WriteHeader(_statusCode)

	w.Write(ToBytes(data))
}

func ResponseJsonSuccess(w http.ResponseWriter, code constant.ResponseStatus, data interface{}, statusCode ...int) {
	ResponseJson(w, models.ResponseModel{
		Success: true,
		Code:    string(code),
		Data:    data,
	}, statusCode...)
}

func ResponseJsonError(w http.ResponseWriter, code constant.ResponseStatus, message string, statusCode ...int) {
	ResponseJson(w, models.ResponseModel{
		Success: false,
		Code:    string(code),
		Message: message,
	}, statusCode...)
}

func WriterFromContext(ctx context.Context) http.ResponseWriter {
	return ctx.Value(constant.WriterCtxKey).(http.ResponseWriter)
}

func RequestFromContext(ctx context.Context) *http.Request {
	return ctx.Value(constant.HttpRequestCtxKey).(*http.Request)
}
