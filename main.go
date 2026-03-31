package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"mathew_garments_backend/config"
	"mathew_garments_backend/routes"

	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	logDir := "./logs"

	// Create directory if not exists
	err := os.MkdirAll(logDir, os.ModePerm)
	if err != nil {
		log.Println("Error creating log directory:", err)
		return
	}

	file, err := os.OpenFile(logDir+"/log"+time.Now().Format("02012006.15.04.05.000000000")+".log",
		os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)

	if err != nil {
		log.Println("Error open file ", err.Error())
	}
	defer file.Close()
	log.SetOutput(file)
	
	// Load explicitly standard environment variables
	lErr := godotenv.Load()
	if lErr != nil {
		log.Println("Note: .env file not found, using system environment variables")
	}

	// Initialize database
	config.ConnectDB()

	// Setup Routes
	lR := routes.SetupRoutes()

	// Setup CORS
	lC := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // Change this to specific domains in production
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	})

	lHandler := lC.Handler(lR)

	// Start server
	lPort := os.Getenv("PORT")
	if lPort == "" {
		lPort = "8080"
	}

	log.Printf("Server running on port %s", lPort)
	fmt.Println("Server running on port ", lPort)
	log.Fatal(http.ListenAndServe(":"+lPort, lHandler))
}
