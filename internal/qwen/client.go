package qwen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
)

type Client struct {
	APIKey          string
	EmbeddingModel  string
	CompletionModel string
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
	Model string `json:"model"`
	Input struct {
		Messages []Message `json:"messages"`
	} `json:"input"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CompletionResponse struct {
	Output struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	} `json:"output"`
	RequestID string `json:"request_id"`
}

func (c *Client) ChatCompletion(systemPrompt, userPrompt string) (string, error) {
	reqBody := CompletionRequest{
		Model: c.CompletionModel,
	}
	reqBody.Input.Messages = []Message{
		{Role: "user", Content: systemPrompt + "\n\n" + userPrompt},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	fmt.Printf("DEBUG: Completion Request URL: %s\n", "https://dashscope-intl.aliyuncs.com/api/v1/services/aigc/text-generation/generation")
	fmt.Printf("DEBUG: Completion Request JSON: %s\n", string(jsonData))

	// Endpoint for qwen-mt-lite
	req, err := http.NewRequest("POST", "https://dashscope-intl.aliyuncs.com/api/v1/services/aigc/text-generation/generation", bytes.NewBuffer(jsonData))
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

	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Printf("DEBUG: Completion Response Status: %d\n", resp.StatusCode)
	fmt.Printf("DEBUG: Completion Response Body: %s\n", string(body))

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("qwen completion error: %s", string(body))
	}

	var res CompletionResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return "", err
	}

	if len(res.Output.Choices) == 0 {
		return "", fmt.Errorf("no completion choices returned")
	}

	return res.Output.Choices[0].Message.Content, nil
}
