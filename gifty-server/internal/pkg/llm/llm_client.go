package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/yujianfx/gifty-server/internal/config"
	"github.com/yujianfx/gifty-server/internal/model"
)

type LLMClient struct {
	client *http.Client
	config config.AIConfig
}

func NewLLMClient(cfg config.AIConfig) *LLMClient {
	return &LLMClient{
		client: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
		config: cfg,
	}
}

type Message struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type ImageContent struct {
	Type     string `json:"type"`
	ImageURL struct {
		URL string `json:"url"`
	} `json:"image_url"`
}

type TextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type ChatRequest struct {
	Model          string    `json:"model"`
	Messages       []Message `json:"messages"`
	MaxTokens      int       `json:"max_tokens,omitempty"`
	ResponseFormat struct {
		Type       string `json:"type"`
		JSONSchema struct {
			Name   string `json:"name"`
			Schema struct {
				Type       string `json:"type"`
				Properties struct {
					Items struct {
						Type  string `json:"type"`
						Items struct {
							Type       string `json:"type"`
							Properties struct {
								Name struct {
									Type string `json:"type"`
								} `json:"name"`
								Amount struct {
									Type string `json:"type"`
								} `json:"amount"`
								Confidence struct {
									Type string `json:"type"`
								} `json:"confidence"`
							} `json:"properties"`
							Required []string `json:"required"`
						} `json:"items"`
					} `json:"items"`
				} `json:"properties"`
				Required []string `json:"required"`
			} `json:"schema"`
			Strict bool `json:"strict"`
		} `json:"json_schema,omitempty"`
	} `json:"response_format,omitempty"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (c *LLMClient) RecognizeReceipt(imageBase64 string) (*model.AIRecognitionResult, string, error) {
	reqBody := ChatRequest{
		Model:     c.config.Model,
		MaxTokens: c.config.MaxTokens,
	}

	systemPrompt := `你是一个礼簿识别助手。请识别图片中的所有礼金记录。请务必将金额转换为纯阿拉伯数字(例如:将"伍佰"转换为500，"1,000"转换为1000)。忽略"元"、"整"等后缀。Confidence指识别置信度，取值0.0-1.0。
关键指令：返回的结果必须是一个合法的 JSON 对象，不要输出任何额外的标记语句。顶层结构必须包含 "items" 数组字段，例如：
{
  "items": [
    { "name": "张三", "amount": 200, "confidence": 0.95 }
  ]
}`

	reqBody.Messages = []Message{
		{
			Role:    "system",
			Content: systemPrompt,
		},
		{
			Role: "user",
			Content: []interface{}{
				TextContent{Type: "text", Text: "请识别这张礼簿的记录，提取姓名和金额。请严格返回带有 items 列表的 json。"},
				ImageContent{
					Type: "image_url",
					ImageURL: struct {
						URL string `json:"url"`
					}{
						URL: fmt.Sprintf("data:image/jpeg;base64,%s", imageBase64),
					},
				},
			},
		},
	}

	// Use simpler json_object type compatible with basic OpenAI implementations like Docker Model Runner
	reqBody.ResponseFormat.Type = "json_object"

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "", err
	}

	req, err := http.NewRequest("POST", c.config.BaseURL+"/chat/completions", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, string(respBody), fmt.Errorf("llm api request failed with status: %d", resp.StatusCode)
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, string(respBody), err
	}

	if len(chatResp.Choices) == 0 {
		return nil, string(respBody), fmt.Errorf("empty llm response")
	}

	content := chatResp.Choices[0].Message.Content
	var result model.AIRecognitionResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, content, err
	}

	return &result, content, nil
}

// RecognizeGifts sends an image to the LLM and returns recognized gift items with price ranges and return suggestions.
func (c *LLMClient) RecognizeGifts(imageBase64 string) (*model.GiftRecognitionResult, string, error) {
	reqBody := ChatRequest{
		Model:     c.config.Model,
		MaxTokens: c.config.MaxTokens,
	}

	systemPrompt := `你是一个礼品识别专家。请识别图片中出现的所有礼品（实物礼物）。
对于每件礼品，请提供：
- gift_name: 礼品名称（例如：茅台酒、鲜花、蛋糕）
- quantity: 数量（整数，默认1）
- value_min: 市场参考价格下限（人民币，纯数字）
- value_max: 市场参考价格上限（人民币，纯数字）
- return_suggestion: 还礼建议（例如：可回赠茶叶礼盒（¥80-150）或精品糕点）
- confidence: 识别置信度（0.0-1.0）

关键指令：返回合法的 JSON 对象，不要输出任何额外内容。顶层结构必须包含 "items" 数组字段：
{
  "items": [
    { "gift_name": "茅台酒", "quantity": 2, "value_min": 1500, "value_max": 2000, "return_suggestion": "可回赠高档茶叶礼盒（¥200-300）", "confidence": 0.95 }
  ]
}`

	reqBody.Messages = []Message{
		{Role: "system", Content: systemPrompt},
		{
			Role: "user",
			Content: []interface{}{
				TextContent{Type: "text", Text: "请识别图中的礼品，严格按照指定的 JSON 格式返回。"},
				ImageContent{
					Type: "image_url",
					ImageURL: struct {
						URL string `json:"url"`
					}{URL: fmt.Sprintf("data:image/jpeg;base64,%s", imageBase64)},
				},
			},
		},
	}
	reqBody.ResponseFormat.Type = "json_object"

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "", err
	}

	req, err := http.NewRequest("POST", c.config.BaseURL+"/chat/completions", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, string(respBody), fmt.Errorf("llm api request failed with status: %d", resp.StatusCode)
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, string(respBody), err
	}

	if len(chatResp.Choices) == 0 {
		return nil, string(respBody), fmt.Errorf("empty llm response")
	}

	content := chatResp.Choices[0].Message.Content
	var result model.GiftRecognitionResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, content, err
	}

	return &result, content, nil
}
