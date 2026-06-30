package third_services

import (
	"context"
	"encoding/json"
	"go-base-api/global"
	"net/http"

	"google.golang.org/genai"
)

type AIService struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewAIService() *AIService {
	return &AIService{
		apiKey:     global.Config.AIApiKey,
		baseURL:    global.Config.AIUrl, // base mặc định
		httpClient: http.DefaultClient,
	}
}

func (s *AIService) formatPrompt(prompt string) string {
	// prompt += ". Trả lời duy nhất bằng JSON hợp lệ, **không được bọc trong markdown** (ví dụ: không dùng ```json). Trả về dưới dạng: {data: <kết quả>}."
	return prompt
}

func (s *AIService) parseCompletionResponse(content string) (string, error) {
	type responseFormat struct {
		Data string `json:"data"`
	}
	var result responseFormat
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return "", err
	}
	return result.Data, nil
}

func (s *AIService) GenerateResult(
	ctx context.Context,
	prompt string,
	maxTokens int,
	temperature float32,
) (string, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  s.apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return "", err
	}
	// SDK tự format Contents/Parts
	resp, err := client.Models.GenerateContent(
		ctx,
		global.Config.AIModel,
		genai.Text(s.formatPrompt(prompt)),
		&genai.GenerateContentConfig{
			Temperature:      genai.Ptr[float32](temperature),
			MaxOutputTokens:  int32(maxTokens),
			ResponseMIMEType: "application/json",
			ResponseSchema: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"data": {Type: genai.TypeString},
				},
			},
		},
	)
	if err != nil {
		return "", err
	}
	return s.parseCompletionResponse(resp.Text())
}
