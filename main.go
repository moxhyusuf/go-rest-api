package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/moxhyusuf/go-rest-api/handlers"
	"github.com/moxhyusuf/go-rest-api/middleware"
)

func main() {
	const port = ":8080"

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handlers.HealthCheck)

	mux.HandleFunc("GET /api/users", handlers.GetUsers)
	mux.HandleFunc("GET /api/users/{id}", handlers.GetUser)
	mux.HandleFunc("POST /api/users", handlers.CreateUser)
	mux.HandleFunc("PUT /api/users/{id}", handlers.UpdateUser)
	mux.HandleFunc("DELETE /api/users/{id}", handlers.DeleteUser)

	handler := middleware.Logger(mux)
	handler = middleware.CORS(handler)

	// Start server
	fmt.Printf("Server running at http://localhost%s\n", port)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET    /health                - Health check")
	fmt.Println("  GET    /api/users              - Get all users")
	fmt.Println("  GET    /api/users/{id}         - Get user by ID")
	fmt.Println("  POST   /api/users              - Create new user")
	fmt.Println("  PUT    /api/users/{id}         - Update user")
	fmt.Println("  DELETE /api/users/{id}         - Delete user")

	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
