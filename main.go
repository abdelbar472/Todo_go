package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "modernc.org/sqlite"

	"my-project/auth"
	"my-project/todo"
	"my-project/user"
)

const jwtSecret = "change-me-in-production"

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	db, err := sql.Open("sqlite", "./app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		log.Fatal("Failed to enable foreign keys:", err)
	}

	// 1. Repositories
	userRepo := user.NewRepository(db)
	if err := userRepo.InitSchema(); err != nil {
		log.Fatal("User DB init failed:", err)
	}

	todoRepo := todo.NewRepository(db)
	if err := todoRepo.InitSchema(); err != nil {
		log.Fatal("Todo DB init failed:", err)
	}

	// 2. Services (Dependency Injection)
	userService := user.NewService(userRepo, jwtSecret)
	todoService := todo.NewService(todoRepo, userRepo)

	// 3. Routing
	mux := http.NewServeMux()
	user.RegisterRoutes(mux, userService)
	todo.RegisterRoutes(mux, todoService, auth.Middleware(jwtSecret))

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", loggingMiddleware(mux)))
}