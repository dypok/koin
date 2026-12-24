package bot

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type TelegramClient struct {
	Token         string
	WebhookSecret string
	Username      string
	http          *http.Client
}

func NewTelegramClient(token, secret, username string) *TelegramClient {
	return &TelegramClient{
		Token:         token,
		WebhookSecret: secret,
		Username:      username,
		http:          &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *TelegramClient) IsConfigured() bool {
	return c.Token != ""
}

func (c *TelegramClient) VerifySecretHeader(headerVal string) bool {
	if c.WebhookSecret == "" {
		return true
	}
	return hmac.Equal([]byte(c.WebhookSecret), []byte(strings.TrimSpace(headerVal)))
}

func (c *TelegramClient) SendReply(ctx context.Context, chatID string, reply BotReply) error {
	if !c.IsConfigured() {
		return nil
	}
	payload := map[string]any{
		"chat_id":    chatID,
		"text":       reply.Text,
		"parse_mode": "Markdown",
	}
	if len(reply.Buttons) > 0 {
		keyboard := make([][]map[string]string, 0, len(reply.Buttons))
		for _, row := range reply.Buttons {
			tgRow := make([]map[string]string, 0, len(row))
			for _, btn := range row {
				tgRow = append(tgRow, map[string]string{
					"text":          btn.Label,
					"callback_data": btn.Data,
				})
			}
			keyboard = append(keyboard, tgRow)
		}
		payload["reply_markup"] = map[string]any{
			"inline_keyboard": keyboard,
		}
	}
	return c.postJSON(ctx, "sendMessage", payload)
}

func (c *TelegramClient) AnswerCallback(ctx context.Context, callbackQueryID string) {
	if !c.IsConfigured() || callbackQueryID == "" {
		return
	}
	_ = c.postJSON(ctx, "answerCallbackQuery", map[string]any{
		"callback_query_id": callbackQueryID,
	})
}

func (c *TelegramClient) DownloadFile(ctx context.Context, fileID string) ([]byte, string, error) {
	if !c.IsConfigured() {
		return nil, "", fmt.Errorf("telegram token no configurado")
	}
	url := fmt.Sprintf("https://api.telegram.org/bot%s/getFile?file_id=%s", c.Token, fileID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	var meta struct {
		OK     bool `json:"ok"`
		Result struct {
			FilePath string `json:"file_path"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, "", err
	}
	if !meta.OK || meta.Result.FilePath == "" {
		return nil, "", fmt.Errorf("no se pudo obtener file_path de Telegram")
	}

	dlURL := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", c.Token, meta.Result.FilePath)
	dlReq, err := http.NewRequestWithContext(ctx, http.MethodGet, dlURL, nil)
	if err != nil {
		return nil, "", err
	}
	dlResp, err := c.http.Do(dlReq)
	if err != nil {
		return nil, "", err
	}
	defer dlResp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(dlResp.Body, 10<<20))
	if err != nil {
		return nil, "", err
	}
	return data, meta.Result.FilePath, nil
}

func (c *TelegramClient) postJSON(ctx context.Context, method string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://api.telegram.org/bot%s/%s", c.Token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("telegram %s error (%d): %s", method, resp.StatusCode, string(body))
	}
	return nil
}

// WhatsAppClient handles Meta WhatsApp Cloud API messages, signatures and media.
type WhatsAppClient struct {
	AccessToken   string
	PhoneNumberID string
	VerifyToken   string
	AppSecret     string
	http          *http.Client
}

func NewWhatsAppClient(token, phoneID, verifyToken, appSecret string) *WhatsAppClient {
	return &WhatsAppClient{
		AccessToken:   token,
		PhoneNumberID: phoneID,
		VerifyToken:   verifyToken,
		AppSecret:     appSecret,
		http:          &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *WhatsAppClient) IsConfigured() bool {
	return c.AccessToken != "" && c.PhoneNumberID != ""
}

func (c *WhatsAppClient) VerifySignature(rawBody []byte, signatureHeader string) bool {
	if c.AppSecret == "" {
		return true
	}
	if !strings.HasPrefix(signatureHeader, "sha256=") {
		return false
	}
	sigHex := strings.TrimPrefix(signatureHeader, "sha256=")
	mac := hmac.New(sha256.New, []byte(c.AppSecret))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(sigHex))
}

func (c *WhatsAppClient) SendReply(ctx context.Context, toPhone string, reply BotReply) error {
	if !c.IsConfigured() {
		return nil
	}
	// Flatten buttons (WhatsApp reply buttons allow up to 3 buttons)
	flat := make([]BotButton, 0)
	for _, row := range reply.Buttons {
		for _, b := range row {
			if len(flat) < 3 {
				flat = append(flat, b)
			}
		}
	}

	var payload map[string]any
	if len(flat) > 0 {
		waButtons := make([]map[string]any, 0, len(flat))
		for _, b := range flat {
			title := b.Label
			if len(title) > 20 {
				title = title[:20]
			}
			waButtons = append(waButtons, map[string]any{
				"type": "reply",
				"reply": map[string]string{
					"id":    b.Data,
					"title": title,
				},
			})
		}
		payload = map[string]any{
			"messaging_product": "whatsapp",
			"to":                toPhone,
			"type":              "interactive",
			"interactive": map[string]any{
				"type": "button",
				"body": map[string]string{"text": reply.Text},
				"action": map[string]any{
					"buttons": waButtons,
				},
			},
		}
	} else {
		payload = map[string]any{
			"messaging_product": "whatsapp",
			"to":                toPhone,
			"type":              "text",
			"text":              map[string]string{"body": reply.Text},
		}
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("https://graph.facebook.com/v20.0/%s/messages", c.PhoneNumberID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("whatsapp send error (%d): %s", resp.StatusCode, string(body))
	}
	return nil
}

func (c *WhatsAppClient) DownloadMedia(ctx context.Context, mediaID string) ([]byte, string, error) {
	if !c.IsConfigured() {
		return nil, "", fmt.Errorf("whatsapp no configurado")
	}
	metaURL := fmt.Sprintf("https://graph.facebook.com/v20.0/%s", mediaID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, metaURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	var meta struct {
		URL      string `json:"url"`
		MimeType string `json:"mime_type"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, "", err
	}
	if meta.URL == "" {
		return nil, "", fmt.Errorf("media URL vacía en WhatsApp")
	}

	dlReq, err := http.NewRequestWithContext(ctx, http.MethodGet, meta.URL, nil)
	if err != nil {
		return nil, "", err
	}
	dlReq.Header.Set("Authorization", "Bearer "+c.AccessToken)
	dlResp, err := c.http.Do(dlReq)
	if err != nil {
		return nil, "", err
	}
	defer dlResp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(dlResp.Body, 10<<20))
	if err != nil {
		return nil, "", err
	}
	ext := "voice.ogg"
	if strings.Contains(meta.MimeType, "mp4") || strings.Contains(meta.MimeType, "m4a") {
		ext = "voice.m4a"
	} else if strings.Contains(meta.MimeType, "mpeg") {
		ext = "voice.mp3"
	}
	return data, ext, nil
}
