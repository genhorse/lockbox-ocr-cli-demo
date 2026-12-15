package main

import (
    "bytes"
    "encoding/base64"
    "encoding/json"
    "errors"
    "flag"
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "time"
)

// chatContentPart represents either a text prompt or a base64-encoded image payload.
type chatContentPart struct {
    Type     string    `json:"type"`
    Text     string    `json:"text,omitempty"`
    ImageURL *imageURL `json:"image_url,omitempty"`
}

// imageURL holds the inline data URL for vision-language models.
type imageURL struct {
    URL string `json:"url"`
}

// chatMessage represents a single OpenAI-compatible message turn.
type chatMessage struct {
    Role    string            `json:"role"`
    Content []chatContentPart `json:"content"`
}

// chatCompletionRequest is sent to the local llama-server endpoint.
type chatCompletionRequest struct {
    Model       string        `json:"model"`
    Messages    []chatMessage `json:"messages"`
    Temperature float64       `json:"temperature"`
    MaxTokens   int           `json:"max_tokens"`
}

// chatCompletionResponse parses the assistant message from llama-server.
type chatCompletionResponse struct {
    Choices []struct {
	Message struct {
	    Content string `json:"content"`
	} `json:"message"`
    } `json:"choices"`
}

// detectMimeType maps supported file extensions to standard MIME types.
func detectMimeType(filePath string) (string, error) {
    ext := strings.ToLower(filepath.Ext(filePath))
    switch ext {
    case ".png":
	return "image/png", nil
    case ".jpg", ".jpeg":
	return "image/jpeg", nil
    case ".webp":
	return "image/webp", nil
    default:
	return "", fmt.Errorf("unsupported image format %q (use .png, .jpg, .jpeg, or .webp)", ext)
    }
}

// encodeImageAsDataURL reads an image from disk and encodes it as a base64 data URL.
func encodeImageAsDataURL(filePath string) (string, error) {
    raw, err := os.ReadFile(filePath)
    if err != nil {
	return "", fmt.Errorf("failed to read image file: %w", err)
    }
    if len(raw) == 0 {
	return "", errors.New("image file is empty")
    }

    mimeType, err := detectMimeType(filePath)
    if err != nil {
	return "", err
    }

    encoded := base64.StdEncoding.EncodeToString(raw)
    return fmt.Sprintf("data:%s;base64,%s", mimeType, encoded), nil
}

// runVisionOCR sends the encoded image and instruction to a local llama-server instance.
func runVisionOCR(endpoint, model, imagePath, prompt string, maxTokens int, timeout time.Duration) (string, error) {
    dataURL, err := encodeImageAsDataURL(imagePath)
    if err != nil {
	return "", err
    }

    reqPayload := chatCompletionRequest{
	Model: model,
	Messages: []chatMessage{
	    {
		Role: "user",
		Content: []chatContentPart{
		    {
			Type: "image_url",
			ImageURL: &imageURL{
			    URL: dataURL,
			},
		    },
		    {
			Type: "text",
			Text: prompt,
		    },
		},
	    },
	},
	Temperature: 0.0,
	MaxTokens:   maxTokens,
    }

    bodyBytes, err := json.Marshal(reqPayload)
    if err != nil {
	return "", fmt.Errorf("failed to marshal request JSON: %w", err)
    }

    client := &http.Client{
	Timeout: timeout,
    }

    req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
    if err != nil {
	return "", fmt.Errorf("failed to build HTTP request: %w", err)
    }
    req.Header.Set("Content-Type", "application/json")

    resp, err := client.Do(req)
    if err != nil {
	return "", fmt.Errorf("failed to reach llama-server at %s: %w", endpoint, err)
    }
    defer resp.Body.Close()

    respBytes, err := io.ReadAll(resp.Body)
    if err != nil {
	return "", fmt.Errorf("failed to read response body: %w", err)
    }

    if resp.StatusCode < 200 || resp.StatusCode >= 300 {
	return "", fmt.Errorf("llama-server returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
    }

    var parsed chatCompletionResponse
    if err := json.Unmarshal(respBytes, &parsed); err != nil {
	return "", fmt.Errorf("failed to parse JSON response: %w", err)
    }

    if len(parsed.Choices) == 0 {
	return "", errors.New("no completion choices returned by llama-server")
    }

    return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

func main() {
    imagePath := flag.String("image", "", "Path to input document image (.png, .jpg, .jpeg, .webp)")
    endpoint := flag.String("endpoint", "http://127.0.0.1:8082/v1/chat/completions", "Local llama-server chat completions URL")
    model := flag.String("model", "Qwen3VL-2B-Instruct-Q4_K_M.gguf", "Model identifier")
    prompt := flag.String("prompt", "Extract all text, numbers, table rows, dates, and document identifiers accurately as plain text.", "OCR extraction instruction")
    maxTokens := flag.Int("max-tokens", 1024, "Maximum generated tokens")
    timeoutSec := flag.Int("timeout", 180, "HTTP request timeout in seconds")
    flag.Parse()

    if strings.TrimSpace(*imagePath) == "" {
	fmt.Fprintln(os.Stderr, "Usage: lockbox-ocr-cli-demo -image path/to/delivery_note.png")
	flag.PrintDefaults()
	os.Exit(2)
    }

    start := time.Now()
    extractedText, err := runVisionOCR(
	*endpoint,
	*model,
	*imagePath,
	*prompt,
	*maxTokens,
	time.Duration(*timeoutSec)*time.Second,
    )
    if err != nil {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
    }

    elapsed := time.Since(start).Round(10 * time.Millisecond)
    fmt.Println(extractedText)
    fmt.Fprintf(os.Stderr, "\n[Completed in %s]\n", elapsed)
}