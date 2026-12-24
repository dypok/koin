package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

var ErrSTTNotConfigured = errors.New("transcripción de audio no configurada (define STT_API_KEY u OPENAI_API_KEY)")

type STTClient struct {
	APIURL string
	APIKey string
	Model  string
	http   *http.Client
}

func NewSTTClient(apiURL, apiKey, model string) *STTClient {
	if apiURL == "" {
		apiURL = "https://api.openai.com/v1/audio/transcriptions"
	}
	if model == "" {
		model = "whisper-1"
	}
	return &STTClient{
		APIURL: apiURL,
		APIKey: apiKey,
		Model:  model,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *STTClient) IsConfigured() bool {
	return c.APIKey != ""
}

// Transcribe sends raw audio bytes (.ogg/.opus/.m4a/.mp3) to an OpenAI-compatible Whisper endpoint.
func (c *STTClient) Transcribe(ctx context.Context, audioBytes []byte, filename string) (string, error) {
	if !c.IsConfigured() {
		return "", ErrSTTNotConfigured
	}
	if filename == "" {
		filename = "voice.ogg"
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audioBytes); err != nil {
		return "", err
	}
	_ = writer.WriteField("model", c.Model)
	_ = writer.WriteField("language", "es")
	if err := writer.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.APIURL, &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("STT error (%d): %s", resp.StatusCode, string(body))
	}

	var out struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Text), nil
}
