package handlers

import (
	"encoding/json"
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
		ExternalID string          `json:"external_id"`
		Metadata   json.RawMessage `json:"metadata"`
	}
	var req Request
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized: tenant_id missing"})
	}

	if req.ExternalID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "external_id is required"})
	}

	if len(req.Metadata) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "metadata is required"})
	}

	// 1. Generate descriptive content using Qwen from metadata
	systemPrompt := "You are a product information specialist. Given the following raw product metadata in JSON format, generate a comprehensive, natural language representation of the product. CRITICAL: You MUST include ALL information provided in the metadata (such as name, brand, price, technical specifications, ISO, etc.) to ensure the product is searchable by any of these details."
	userPrompt := fmt.Sprintf("Metadata:\n%s", string(req.Metadata))

	content, err := h.QwenClient.ChatCompletion(systemPrompt, userPrompt)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to generate content: %v", err)})
	}

	// 2. Get embedding for the generated content
	embedding, err := h.QwenClient.GetEmbedding(content)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to get embedding: %v", err)})
	}

	// 3. Save to database (Upsert)
	if err := db.IngestDocument(tenantID, req.ExternalID, content, req.Metadata, embedding); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to save document: %v", err)})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":           "document ingested successfully",
		"generated_content": content,
	})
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

	tenantID, _ := c.Get("tenant_id").(string)
	if tenantID == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized: tenant_id missing"})
	}

	// 2. Perform vector search
	results, err := db.SearchDocuments(tenantID, queryEmbedding, 5)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to search documents: %v", err)})
	}

	// 3. Prepare context for Qwen (including metadata for numerical reasoning)
	contextText := ""
	relevantCount := 0
	threshold := 0.6 // Cosine distance threshold (0 = identical, 1 = unrelated)

	for i, res := range results {
		// Log score for debugging
		fmt.Printf("DEBUG: Result [%d] Distance: %f\n", i+1, res.Score)

		// Filter out irrelevant results
		if res.Score > threshold {
			fmt.Printf("DEBUG: Result [%d] skipped (Distance %f > %f)\n", i+1, res.Score, threshold)
			continue
		}

		relevantCount++
		contextText += fmt.Sprintf("[%d] Content: %s\nMetadata: %s\n", relevantCount, res.Content, string(res.Metadata))
	}

	// 4. Get response from Qwen-mt-lite with extreme relevance check
	systemPrompt := `You are an expert product support assistant.
INSTRUCTIONS:
- You will be provided with a context containing product information.
- If the context is empty or does NOT contain products that answer the user's specific request (e.g., they ask for "milk" but the context is empty or only has "electronics"), you MUST say: "I'm sorry, I couldn't find any [item requested] in our catalog."
- DO NOT use your internal knowledge to suggest products not in the context.
- Pay attention to numerical details (price, specs) in the metadata.`

	if relevantCount == 0 {
		contextText = "NO RELEVANT PRODUCTS FOUND."
	}
	userPrompt := fmt.Sprintf("Context:\n%s\n\nQuestion: %s", contextText, req.Query)

	answer, err := h.QwenClient.ChatCompletion(systemPrompt, userPrompt)
	if err != nil {
		// Even if completion fails, we still return the search results
		var filteredResults []db.SearchResult
		for _, res := range results {
			if res.Score <= threshold {
				filteredResults = append(filteredResults, res)
			}
		}
		return c.JSON(http.StatusOK, map[string]interface{}{
			"results": filteredResults,
			"error":   fmt.Sprintf("completion failed: %v", err),
		})
	}

	// 5. Filter the final results array for the response
	var filteredResults []db.SearchResult
	for _, res := range results {
		if res.Score <= threshold {
			filteredResults = append(filteredResults, res)
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"results": filteredResults,
		"answer":  answer,
	})
}
