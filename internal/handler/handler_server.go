package handler

import (
	"git/internal/company"
	"net/http"
)

type HTTPHandler struct {
	users company.User
}

func NewHTTPHandler() *HTTPHandler {
	return &HTTPHandler{
		users: company.User{
			Name: "Petr",
			Age:  18,
		},
	}
}
func (h *HTTPHandler) RegUser(w http.ResponseWriter, r *http.Request) {
	//
}
