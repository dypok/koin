package bot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSTTClientUnconfigured(t *testing.T) {
	client := NewSTTClient("", "", "")
	if client.IsConfigured() {
		t.Fatal("expected IsConfigured() to be false when both APIURL and APIKey are empty")
	}
	_, err := client.Transcribe(context.Background(), []byte("fake"), "voice.ogg")
	if !errors.Is(err, ErrSTTNotConfigured) {
		t.Fatalf("expected ErrSTTNotConfigured, got %v", err)
	}
}

func TestSTTClientKeylessLocalWhisper(t *testing.T) {
	var gotAuth string
	var gotModel string
	var gotLang string
	var gotFilename string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("ParseMultipartForm failed: %v", err)
		}
		gotModel = r.FormValue("model")
		gotLang = r.FormValue("language")
		_, header, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("FormFile failed: %v", err)
		}
		gotFilename = header.Filename
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"text": "  gasté 35 mil en almuerzo  "})
	}))
	defer srv.Close()

	client := NewSTTClient(srv.URL, "", "Systran/faster-whisper-small")
	if !client.IsConfigured() {
		t.Fatal("expected IsConfigured() to be true for custom local URL without API key")
	}

	transcript, err := client.Transcribe(context.Background(), []byte("ogg-bytes"), "nota.ogg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotAuth != "" {
		t.Fatalf("expected no Authorization header for keyless local STT, got %q", gotAuth)
	}
	if gotModel != "Systran/faster-whisper-small" {
		t.Fatalf("model = %q, want %q", gotModel, "Systran/faster-whisper-small")
	}
	if gotLang != "es" {
		t.Fatalf("language = %q, want %q", gotLang, "es")
	}
	if gotFilename != "nota.ogg" {
		t.Fatalf("filename = %q, want %q", gotFilename, "nota.ogg")
	}
	if transcript != "gasté 35 mil en almuerzo" {
		t.Fatalf("transcript = %q, want trimmed text", transcript)
	}
}

func TestSTTClientCloudWithAPIKey(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"text": "café 8 mil"})
	}))
	defer srv.Close()

	client := NewSTTClient(srv.URL, "sk-test-123", "")
	if !client.IsConfigured() {
		t.Fatal("expected IsConfigured() to be true when API key is set")
	}
	transcript, err := client.Transcribe(context.Background(), []byte("audio"), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotAuth != "Bearer sk-test-123" {
		t.Fatalf("Authorization = %q, want %q", gotAuth, "Bearer sk-test-123")
	}
	if transcript != "café 8 mil" {
		t.Fatalf("transcript = %q, want %q", transcript, "café 8 mil")
	}
}
