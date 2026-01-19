package translate

import (
	"context"
	"fmt"
	"os"

	"cloud.google.com/go/translate"
	"golang.org/x/text/language"
	"google.golang.org/api/option"
)

type Client struct {
	client *translate.Client
}

func NewClient() (*Client, error) {
	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GOOGLE_API_KEY is not set")
	}

	ctx := context.Background()
	client, err := translate.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}

	return &Client{client: client}, nil
}

func (c *Client) TranslateToEnglish(ctx context.Context, text string) (translatedText string, sourceLang string, err error) {
	resp, err := c.client.Translate(ctx, []string{text}, language.English, nil)
	if err != nil {
		return "", "", err
	}

	if len(resp) == 0 {
		return "", "", fmt.Errorf("no translation returned")
	}

	return resp[0].Text, resp[0].Source.String(), nil
}

func (c *Client) Close() error {
	return c.client.Close()
}
