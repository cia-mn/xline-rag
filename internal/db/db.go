package db

import (
	"database/sql"
	"encoding/json"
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
			tenant_id TEXT NOT NULL,
			external_id TEXT NOT NULL,
			content TEXT NOT NULL,
			metadata JSONB DEFAULT '{}',
			embedding vector(1024),
			UNIQUE(tenant_id, external_id)
		)
	`)
	if err != nil {
		log.Fatal("Failed to create documents table:", err)
	}

	// Migrating existing table
	_, err = DB.Exec("ALTER TABLE documents ADD COLUMN IF NOT EXISTS tenant_id TEXT DEFAULT 'default'")
	_, err = DB.Exec("ALTER TABLE documents ADD COLUMN IF NOT EXISTS external_id TEXT")
	_, err = DB.Exec("ALTER TABLE documents ADD COLUMN IF NOT EXISTS metadata JSONB DEFAULT '{}'")
	// Ensure external_id has a value for old records if we want to add UNIQUE constraint
	_, err = DB.Exec("UPDATE documents SET external_id = id::text WHERE external_id IS NULL")
	_, err = DB.Exec("ALTER TABLE documents ALTER COLUMN tenant_id SET NOT NULL")
	_, err = DB.Exec("ALTER TABLE documents ALTER COLUMN external_id SET NOT NULL")
	_, err = DB.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_tenant_external ON documents(tenant_id, external_id)")

	// Migrating existing table if dimensions mismatch
	_, err = DB.Exec("ALTER TABLE documents ALTER COLUMN embedding TYPE vector(1024)")
	if err != nil {
		fmt.Printf("Note: ALTER TABLE for embedding failed: %v\n", err)
	}
}

func GetDB() *sql.DB {
	return DB
}

// IngestDocument inserts or updates a document and its embedding (Upsert)
func IngestDocument(tenantID, externalID, content string, metadata json.RawMessage, embedding []float32) error {
	query := `
		INSERT INTO documents (tenant_id, external_id, content, metadata, embedding)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tenant_id, external_id) 
		DO UPDATE SET 
			content = EXCLUDED.content,
			metadata = EXCLUDED.metadata,
			embedding = EXCLUDED.embedding
	`
	_, err := DB.Exec(query, tenantID, externalID, content, metadata, pgvector.NewVector(embedding))
	return err
}

type SearchResult struct {
	Content  string          `json:"content"`
	Metadata json.RawMessage `json:"metadata"`
	Score    float64         `json:"score"`
}

// SearchDocuments performs a vector similarity search filtered by tenant
func SearchDocuments(tenantID string, queryEmbedding []float32, limit int) ([]SearchResult, error) {
	rows, err := DB.Query(`
		SELECT content, metadata, (embedding <=> $2) as score
		FROM documents 
		WHERE tenant_id = $1 
		ORDER BY embedding <=> $2 
		LIMIT $3`, tenantID, pgvector.NewVector(queryEmbedding), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var res SearchResult
		if err := rows.Scan(&res.Content, &res.Metadata, &res.Score); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}

// HybridSearch performs a vector similarity search combined with dynamic SQL filters
func HybridSearch(tenantID string, queryEmbedding []float32, sqlFilter string, limit int) ([]SearchResult, error) {
	baseQuery := `
		SELECT content, metadata, (embedding <=> $2) as score
		FROM documents 
		WHERE tenant_id = $1`

	if sqlFilter != "" {
		baseQuery += " AND (" + sqlFilter + ")"
	}

	baseQuery += `
		ORDER BY embedding <=> $2 
		LIMIT $3`

	rows, err := DB.Query(baseQuery, tenantID, pgvector.NewVector(queryEmbedding), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var res SearchResult
		if err := rows.Scan(&res.Content, &res.Metadata, &res.Score); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, nil
}
