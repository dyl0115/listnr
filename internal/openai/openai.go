// Package openai calls OpenAI's hosted speech-to-text API to transcribe
// audio, and maps its response into listnr's own transcript.Result schema.
package openai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/dyl0115/listnr/internal/transcript"
)

const defaultBaseURL = "https://api.openai.com/v1"

// Options configures a single transcription run.
type Options struct {
	AudioPath string
	APIKey    string
	Model     string
	Language  string
	BaseURL   string // overridable for testing; defaults to the OpenAI API
}

type apiSegment struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

type apiResponse struct {
	Text     string       `json:"text"`
	Duration float64      `json:"duration"`
	Segments []apiSegment `json:"segments"`
}

type apiError struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Transcribe uploads AudioPath to the OpenAI transcription API and returns
// the parsed result.
func Transcribe(opts Options) (*transcript.Result, error) {
	if opts.APIKey == "" {
		return nil, fmt.Errorf("no OpenAI API key configured (pass --api-key or set OPENAI_API_KEY)")
	}
	if opts.Model == "" {
		opts.Model = "whisper-1"
	}
	if opts.BaseURL == "" {
		opts.BaseURL = defaultBaseURL
	}

	f, err := os.Open(opts.AudioPath)
	if err != nil {
		return nil, fmt.Errorf("open audio file: %w", err)
	}
	defer f.Close()

	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	part, err := w.CreateFormFile("file", filepath.Base(opts.AudioPath))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, fmt.Errorf("read audio file: %w", err)
	}

	// verbose_json (segments/word-level timestamps) is only supported by the
	// legacy whisper-1 model. Newer models (gpt-4o-transcribe,
	// gpt-4o-mini-transcribe, gpt-transcribe, ...) only accept json/text.
	responseFormat := "json"
	if opts.Model == "whisper-1" {
		responseFormat = "verbose_json"
	}

	fields := map[string]string{
		"model":           opts.Model,
		"response_format": responseFormat,
	}
	if opts.Language != "" {
		fields["language"] = opts.Language
	}
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			return nil, fmt.Errorf("build request: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, opts.BaseURL+"/audio/transcriptions", &body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+opts.APIKey)

	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call OpenAI API: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read OpenAI response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr apiError
		if err := json.Unmarshal(respBody, &apiErr); err == nil && apiErr.Error.Message != "" {
			return nil, fmt.Errorf("OpenAI API error (%s): %s", resp.Status, apiErr.Error.Message)
		}
		return nil, fmt.Errorf("OpenAI API error (%s): %s", resp.Status, string(respBody))
	}

	var parsed apiResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("parse OpenAI response: %w", err)
	}
	if parsed.Text == "" {
		return nil, fmt.Errorf("OpenAI API returned an empty transcript")
	}

	segments := make([]transcript.Segment, len(parsed.Segments))
	for i, s := range parsed.Segments {
		segments[i] = transcript.Segment{Start: s.Start, End: s.End, Text: s.Text}
	}

	return &transcript.Result{
		Text:     parsed.Text,
		Language: opts.Language,
		Duration: parsed.Duration,
		Segments: segments,
	}, nil
}
