package handlers

import (
	"fmt"
	"net/http"
	"x-line-search-api/internal/db"
	"x-line-search-api/internal/qwen"

	"github.com/labstack/echo/v4"
)

type SearchHandler struct {
	QwenClient *qwen.Client
}

func (h *SearchHandler) Ingest(c echo.Context) error {
	type Request struct {
		Content string `json:"content"`
	}
	var req Request
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	if req.Content == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "content is required"})
	}

	embedding, err := h.QwenClient.GetEmbedding(req.Content)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to get embedding: %v", err)})
	}

	if err := db.IngestDocument(req.Content, embedding); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to save document: %v", err)})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "document ingested successfully"})
}

func (h *SearchHandler) Search(c echo.Context) error {
	type Request struct {
		Query string `json:"query"`
	}
	var req Request
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	if req.Query == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "query is required"})
	}

	// 1. Get embedding for the query
	queryEmbedding, err := h.QwenClient.GetEmbedding(req.Query)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to get query embedding: %v", err)})
	}

	// 2. Perform vector search
	results, err := db.SearchDocuments(queryEmbedding, 5)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to search documents: %v", err)})
	}

	// 3. Prepare context for Qwen
	contextText := ""
	for i, res := range results {
		contextText += fmt.Sprintf("[%d] %s\n", i+1, res.Content)
	}

	// 4. Get response from Qwen-mt-lite
	systemPrompt := "You are a helpful assistant. Use the provided context to answer the user's question accurately. If the context doesn't contain the answer, say you don't know."
	userPrompt := fmt.Sprintf("Context:\n%s\n\nQuestion: %s", contextText, req.Query)

	answer, err := h.QwenClient.ChatCompletion(systemPrompt, userPrompt)
	if err != nil {
		// Even if completion fails, we still return the search results
		return c.JSON(http.StatusOK, map[string]interface{}{
			"results": results,
			"error":   fmt.Sprintf("completion failed: %v", err),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"results": results,
		"answer":  answer,
	})
}
