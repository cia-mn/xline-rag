package main

import (
	"log"
	"os"
	"x-line-search-api/internal/db"
	"x-line-search-api/internal/handlers"
	"x-line-search-api/internal/qwen"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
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

	// Initialize Echo
	e := echo.New()

	// Middlewares
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Handlers
	searchHandler := &handlers.SearchHandler{
		QwenClient: qwenClient,
	}

	// Routes
	v1 := e.Group("/v1")
	v1.POST("/ingest", searchHandler.Ingest)
	v1.POST("/search", searchHandler.Search)

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
