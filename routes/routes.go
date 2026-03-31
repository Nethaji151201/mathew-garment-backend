package routes

import (
	"net/http"

	"github.com/gorilla/mux"
	"mathew_garments_backend/controllers"
	"mathew_garments_backend/middleware"
)

func SetupRoutes() *mux.Router {
	lR := mux.NewRouter()

	// Public routes
	lR.HandleFunc("/api/register", controllers.Register).Methods("POST")
	lR.HandleFunc("/api/login", controllers.Login).Methods("POST")
	lR.HandleFunc("/api/products", controllers.GetProducts).Methods("GET")
	lR.HandleFunc("/api/products/search", controllers.SearchProducts).Methods("GET")
	lR.HandleFunc("/api/categories", controllers.GetCategories).Methods("GET")

	// Protected routes using Subrouter
	lApiProtected := lR.PathPrefix("/api/protected").Subrouter()
	lApiProtected.Use(middleware.AuthMiddleware)

	// Example protected endpoint
	lApiProtected.HandleFunc("/profile", func(pW http.ResponseWriter, pR *http.Request) {
		pW.WriteHeader(http.StatusOK)
		pW.Write([]byte("Protected profile data"))
	}).Methods("GET")

	return lR
}
