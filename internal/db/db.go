package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/pgvector/pgvector-go"
)

var DB *sql.DB

func InitDB() {
	var err error
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL is not set in .env")
	}

	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Successfully connected to Postgres")

	// Ensure pgvector extension exists
	_, err = DB.Exec("CREATE EXTENSION IF NOT EXISTS vector")
	if err != nil {
		log.Fatal("Failed to create pgvector extension:", err)
	}

	// Create documents table if it doesn't exist
	// text-embedding-v4 usually has 1536 dimensions but can be configured.
	// DashScope text-embedding-v3/v4 is 1024 or 1536.
	// Let's use 1024 for v4 as default or check documentation.
	// Documentation says text-embedding-v4 is 1536.
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS documents (
			id SERIAL PRIMARY KEY,
			content TEXT NOT NULL,
			embedding vector(1024)
		)
	`)
	if err != nil {
		log.Fatal("Failed to create documents table:", err)
	}

	// Migrating existing table if dimensions mismatch
	_, err = DB.Exec("ALTER TABLE documents ALTER COLUMN embedding TYPE vector(1024)")
	if err != nil {
		// If it fails, it might be because the column doesn't exist yet or already correct
		fmt.Printf("Note: ALTER TABLE skipped or failed (likely already correct or first run): %v\n", err)
	}
}

func GetDB() *sql.DB {
	return DB
}

// IngestDocument inserts a document and its embedding into the database
func IngestDocument(content string, embedding []float32) error {
	_, err := DB.Exec("INSERT INTO documents (content, embedding) VALUES ($1, $2)", content, pgvector.NewVector(embedding))
	return err
}

type SearchResult struct {
	Content string
}

// SearchDocuments performs a vector similarity search
func SearchDocuments(queryEmbedding []float32, limit int) ([]SearchResult, error) {
	rows, err := DB.Query("SELECT content FROM documents ORDER BY embedding <-> $1 LIMIT $2", pgvector.NewVector(queryEmbedding), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var res SearchResult
		if err := rows.Scan(&res.Content); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}
