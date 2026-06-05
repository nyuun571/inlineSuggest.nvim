package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
)

type LlamaClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewLlamaClient(url string) *LlamaClient {
	return &LlamaClient{
		BaseURL:    url,
		HTTPClient: &http.Client{},
	}
}

type completionRequest struct {
	InputPrefix string   `json:"input_prefix"`
	InputSuffix string   `json:"input_suffix"`
	NPredict    int      `json:"n_predict"`
	Temperature float64  `json:"temperature"`
	Stop        []string `json:"stop"`
}

type completionResponse struct {
	Content string `json:"content"`
}

func (c *LlamaClient) Complete(ctx context.Context, prefix, suffix string) (string, error) {
	reqBody := completionRequest{
		InputPrefix: prefix,
		InputSuffix: suffix,
		NPredict:    30, // 提案する最大トークン数
		Temperature: 0.1,
		Stop:        []string{"<|file_separator|>", "\n\n"},
	}
	jsonData, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var compResp completionResponse
	if err := json.Unmarshal(body, &compResp); err != nil {
		return "", err
	}

	return compResp.Content, nil
}
