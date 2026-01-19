package qwen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Client struct {
	APIKey          string
	EmbeddingModel  string
	CompletionModel string
}

type IntentAnalysis struct {
	SemanticQuery string `json:"semantic_query"`
	SQLFilters    string `json:"sql_filters"`
	Category      string `json:"category"`
	Language      string `json:"language"`
}

func NewClient() *Client {
	return &Client{
		APIKey:          os.Getenv("QWEN_API_KEY"),
		EmbeddingModel:  os.Getenv("EMBEDDING_MODEL"),
		CompletionModel: os.Getenv("COMPLETION_MODEL"),
	}
}

type EmbeddingRequest struct {
	Model string `json:"model"`
	Input struct {
		Texts []string `json:"texts"`
	} `json:"input"`
	Parameters struct {
		TextType string `json:"text_type"`
	} `json:"parameters"`
}

type EmbeddingResponse struct {
	Output struct {
		Embeddings []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"embeddings"`
	} `json:"output"`
	RequestID string `json:"request_id"`
	Code      string `json:"code"`
	Message   string `json:"message"`
}

func (c *Client) GetEmbedding(text string) ([]float32, error) {
	reqBody := EmbeddingRequest{
		Model: c.EmbeddingModel,
	}
	reqBody.Input.Texts = []string{text}
	reqBody.Parameters.TextType = "document"

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	fmt.Printf("DEBUG: Embedding Request URL: %s\n", "https://dashscope-intl.aliyuncs.com/api/v1/services/embeddings/text-embedding/text-embedding")
	fmt.Printf("DEBUG: Embedding Request JSON: %s\n", string(jsonData))

	req, err := http.NewRequest("POST", "https://dashscope-intl.aliyuncs.com/api/v1/services/embeddings/text-embedding/text-embedding", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("qwen embedding error: %s", string(body))
	}

	var res EmbeddingResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}

	if len(res.Output.Embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}

	return res.Output.Embeddings[0].Embedding, nil
}

type CompletionRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	RequestID string `json:"id"`
}

func (c *Client) ChatCompletion(systemPrompt, userPrompt string) (string, error) {
	reqBody := CompletionRequest{
		Model: c.CompletionModel,
	}
	reqBody.Messages = []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userPrompt},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	fmt.Printf("DEBUG: Completion Request JSON: %s\n", string(jsonData))

	req, err := http.NewRequest("POST", "https://dashscope-intl.aliyuncs.com/compatible-mode/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("DEBUG: Completion Response JSON: %s\n", string(body))
	fmt.Printf("DEBUG: Completion Response Status: %d\n", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("qwen completion error: %s", string(body))
	}

	var res CompletionResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return "", err
	}

	if len(res.Choices) == 0 {
		return "", fmt.Errorf("no completion choices returned")
	}

	return res.Choices[0].Message.Content, nil
}

func (c *Client) AnalyzeIntent(query string) (*IntentAnalysis, error) {
	systemPrompt := `You are a search intent analyzer for a retail catalog. Your goal is to extract semantic search terms and PostgreSQL filters from a user query in any language (especially English, Mongolian, and Chinese).
The catalog stores metadata in a JSONB column named 'metadata'. 
Common fields in 'metadata' include 'price' (numeric), 'brand' (text), 'category' (text), 'color' (text).

Output strictly a JSON object with:
- semantic_query: The core product/topic terms for vector search. If the query is in Mongolian or Chinese, translate these terms to English to improve vector search across an English catalog, or keep them if they are common technical terms.
- sql_filters: A valid PostgreSQL WHERE clause fragment using metadata->> and type casting. 
  Example: (metadata->>'price')::numeric < 2500
  Use empty string if no filters are needed.
- category: A general category name in English.
- language: The language of the user query (e.g., "English", "Mongolian", "Chinese").

Rules for Extraction:
- "200 доллараас үнэтэй" (Mongolian) -> (metadata->>'price')::numeric > 200
- "价格低于500" (Chinese) -> (metadata->>'price')::numeric < 500
- "headphones under $100" (English) -> (metadata->>'price')::numeric < 100
- Extract brands and specific attributes regardless of language.
- IMPORTANT: Use EMPTY string for sql_filters if NO specific constraints are explicitly mentioned.
- NEVER assume a brand or category if it's not in the query.`

	userPrompt := fmt.Sprintf("Query: %s", query)

	response, err := c.ChatCompletion(systemPrompt, userPrompt)
	if err != nil {
		return nil, err
	}

	// Clean markdown formatting if present
	if len(response) > 7 && response[:7] == "```json" {
		response = response[7:]
		if len(response) > 3 && response[len(response)-3:] == "```" {
			response = response[:len(response)-3]
		}
	} else if len(response) > 3 && response[:3] == "```" {
		response = response[3:]
		if len(response) > 3 && response[len(response)-3:] == "```" {
			response = response[:len(response)-3]
		}
	}

	var analysis IntentAnalysis
	if err := json.Unmarshal([]byte(response), &analysis); err != nil {
		fmt.Printf("DEBUG: Failed to parse IntentAnalysis JSON: %s\n", response)
		return nil, fmt.Errorf("failed to parse intent analysis: %v", err)
	}

	return &analysis, nil
}
