package main

import (
	"log"
	"os"
	"x-line-search-api/internal/db"
	"x-line-search-api/internal/handlers"
	"x-line-search-api/internal/qwen"
	"x-line-search-api/internal/translate"

	customMiddleware "x-line-search-api/internal/middleware"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize Database
	db.InitDB()
	defer db.GetDB().Close()

	// Initialize Qwen Client
	qwenClient := qwen.NewClient()

	// Initialize Translate Client
	translateClient, err := translate.NewClient()
	if err != nil {
		log.Printf("Warning: Google Translate Client not initialized: %v. Falling back to LLM-only translation.\n", err)
	} else {
		defer translateClient.Close()
	}

	// Initialize Echo
	e := echo.New()

	// Middlewares
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.CORS())

	// Handlers
	searchHandler := &handlers.SearchHandler{
		QwenClient:      qwenClient,
		TranslateClient: translateClient,
	}

	// Routes
	v1 := e.Group("/v1")
	v1.Use(customMiddleware.APIKeyAuth)
	v1.POST("/ingest", searchHandler.Ingest)
	v1.POST("/search", searchHandler.Search)

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
