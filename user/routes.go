package user

import "net/http"

func RegisterRoutes(mux *http.ServeMux, service Service) {
	h := NewHandler(service)
	mux.HandleFunc("/signup", h.HandleSignup)
	mux.HandleFunc("/login", h.HandleLogin)
	mux.HandleFunc("/users", h.HandleUsers)
	mux.HandleFunc("/users/", h.HandleUserByID)
}