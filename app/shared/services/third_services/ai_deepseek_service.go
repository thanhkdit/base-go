package third_services

// import (
// 	"bytes"
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"go-base-api/global"
// 	"net/http"
// )

// type AIService struct {
// 	apiKey     string
// 	baseURL    string
// 	httpClient *http.Client
// }

// type ChatMessage struct {
// 	Role    string `json:"role"`
// 	Content string `json:"content"`
// }

// type ChatCompletionRequest struct {
// 	Model       string        `json:"model"`
// 	Messages    []ChatMessage `json:"messages"`
// 	MaxTokens   int           `json:"max_tokens"`
// 	Temperature float32       `json:"temperature"`
// 	Stream      bool          `json:"stream"` // Set to true if you want streaming responses
// }

// type ChatCompletionResponse struct {
// 	ID      string `json:"id"`
// 	Object  string `json:"object"`
// 	Created int64  `json:"created"`
// 	Choices []struct {
// 		Message struct {
// 			Role    string `json:"role"`
// 			Content string `json:"content"`
// 		} `json:"message"`
// 		FinishReason string `json:"finish_reason"`
// 	} `json:"choices"`
// }

// func NewAIService() *AIService {
// 	return &AIService{
// 		apiKey:     global.Config.AIApiKey,
// 		baseURL:    global.Config.AIUrl,
// 		httpClient: &http.Client{},
// 	}
// }

// func (s *AIService) parseCompletionResponse(resp *http.Response) (string, error) {
// 	if resp.StatusCode != http.StatusOK {
// 		var errorResponse struct {
// 			Error struct {
// 				Message string `json:"message"`
// 			} `json:"error"`
// 		}
// 		if err := json.NewDecoder(resp.Body).Decode(&errorResponse); err != nil {
// 			return "", fmt.Errorf("API error (status %d)", resp.StatusCode)
// 		}
// 		return "", fmt.Errorf("API error: %s", errorResponse.Error.Message)
// 	}

// 	var completion ChatCompletionResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&completion); err != nil {
// 		return "", fmt.Errorf("error decoding response: %w", err)
// 	}

// 	if len(completion.Choices) == 0 {
// 		return "", fmt.Errorf("no completion choices returned")
// 	}

// 	content := completion.Choices[0].Message.Content
// 	var result struct {
// 		Data string `json:"data"`
// 	}
// 	if err := json.Unmarshal([]byte(content), &result); err != nil {
// 		return "", fmt.Errorf("error parsing AI response as JSON: %w. Raw content: %s", err, content)
// 	}

// 	return result.Data, nil
// }

// func (s *AIService) FormatPrompt(prompt string) string {
// 	prompt = prompt + ". Hãy chỉ trả về kết quả ở định dạng JSON hợp lệ, không thêm bất kỳ text nào ngoài JSON. Định dạng: {\"data\": \"<kết quả>\"}"
// 	return prompt
// }

// func (s *AIService) GenerateResult(ctx context.Context, prompt string, maxTokens int, temperature float32) (string, error) {
// 	reqBody := ChatCompletionRequest{
// 		Model: global.Config.AIModel,
// 		Messages: []ChatMessage{
// 			{
// 				Role:    "user",
// 				Content: s.FormatPrompt(prompt),
// 			},
// 		},
// 		MaxTokens:   maxTokens,
// 		Temperature: temperature,
// 		Stream:      false,
// 	}

// 	jsonData, err := json.Marshal(reqBody)
// 	if err != nil {
// 		return "", fmt.Errorf("error marshaling request: %w", err)
// 	}

// 	req, err := http.NewRequestWithContext(ctx, "POST", s.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return "", fmt.Errorf("error creating request: %w", err)
// 	}

// 	req.Header.Set("Authorization", "Bearer "+s.apiKey)
// 	req.Header.Set("Content-Type", "application/json")

// 	resp, err := s.httpClient.Do(req)

// 	if err != nil {
// 		return "", fmt.Errorf("error making request: %w", err)
// 	}
// 	defer resp.Body.Close()

// 	return s.parseCompletionResponse(resp)
// }
