package todo

import "net/http"

func RegisterRoutes(mux *http.ServeMux, service Service, requireAuth func(http.Handler) http.Handler) {
	h := NewHandler(service)
	mux.Handle("/todos", requireAuth(http.HandlerFunc(h.HandleTodos)))
	mux.Handle("/todos/", requireAuth(http.HandlerFunc(h.HandleTodoByID)))
}