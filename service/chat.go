package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/1440603524/forma-api/model"
)

const (
	chatContextLimit = 20
	maxToolRounds    = 5
	defaultListDays  = 30
	maxListDays      = 365
	maxListRecords   = 100
	chatReplyTimeout = 45 * time.Second
	chatSaveTimeout  = 5 * time.Second
)

var mealLabels = map[model.MealKind]string{
	model.MealBreakfast: "早餐",
	model.MealLunch:     "午餐",
	model.MealDinner:    "晚餐",
	model.MealSnack:     "加餐",
}

type llmMessage struct {
	Role       string        `json:"role"`
	Content    any           `json:"content,omitempty"`
	ToolCalls  []llmToolCall `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
	Name       string        `json:"name,omitempty"`
}

type llmContentPart struct {
	Type     string       `json:"type"`
	Text     string       `json:"text,omitempty"`
	ImageURL *llmImageURL `json:"image_url,omitempty"`
}

type llmImageURL struct {
	URL string `json:"url"`
}

type llmToolCall struct {
	ID           string          `json:"id"`
	Type         string          `json:"type"`
	Function     llmFunctionCall `json:"function"`
	ExtraContent json.RawMessage `json:"extra_content,omitempty"`
}

type llmFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type llmChatRequest struct {
	Model    string       `json:"model"`
	Messages []llmMessage `json:"messages"`
	Tools    []any        `json:"tools,omitempty"`
}

type llmChatResponse struct {
	Choices []struct {
		Message llmMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type ChatExchange struct {
	UserMessage      model.ChatMessage `json:"userMessage"`      // 用户消息
	AssistantMessage model.ChatMessage `json:"assistantMessage"` // AI 回复
}

func (s *ChatService) Reply(ctx context.Context, userContent, imageDataURL string) (ChatExchange, error) {
	if s.llm.BaseURL == "" || s.llm.APIKey == "" || s.llm.Model == "" {
		return ChatExchange{}, errors.New("LLM 配置未完成")
	}

	ctx, cancel := context.WithTimeout(ctx, chatReplyTimeout)
	defer cancel()

	var history []model.ChatMessage
	err := s.database.WithContext(ctx).Order("id DESC").Limit(chatContextLimit).Find(&history).Error
	if err != nil {
		return ChatExchange{}, err
	}

	now := time.Now().In(s.location)
	messages := make([]llmMessage, 0, len(history)+2)
	messages = append(messages, llmMessage{
		Role:    "system",
		Content: buildSystemPrompt(now),
	})

	for i := len(history) - 1; i >= 0; i-- {
		messages = append(messages, llmMessage{
			Role:    history[i].Role,
			Content: history[i].Content,
		})
	}

	messages = append(messages, buildUserMessage(userContent, imageDataURL))

	actions := []string{}
	replyText := ""
	llmFailed := false

	for range maxToolRounds {
		assistant, err := s.callLLM(ctx, messages, true)
		if err != nil {
			if len(actions) > 0 {
				log.Printf("chat reply fallback after actions: %v", err)
				llmFailed = true
				break
			}
			return ChatExchange{}, err
		}

		if len(assistant.ToolCalls) == 0 {
			replyText = strings.TrimSpace(messageText(assistant.Content))
			break
		}

		messages = append(messages, assistant)

		for _, toolCall := range assistant.ToolCalls {
			result, action := s.executeTool(ctx, toolCall.Function)
			if action != "" {
				actions = append(actions, action)
			}

			messages = append(messages, llmMessage{
				Role:       "tool",
				ToolCallID: toolCall.ID,
				Name:       toolCall.Function.Name,
				Content:    result,
			})
		}
	}

	if replyText == "" && !llmFailed {
		assistant, err := s.callLLM(ctx, messages, false)
		if err != nil {
			if len(actions) > 0 {
				log.Printf("chat final summary fallback after actions: %v", err)
			} else {
				return ChatExchange{}, err
			}
		} else {
			replyText = strings.TrimSpace(messageText(assistant.Content))
		}
	}

	if replyText == "" && len(actions) > 0 {
		replyText = "已完成：" + strings.Join(actions, "；") + "。"
	}

	if replyText == "" {
		return ChatExchange{}, errors.New("模型未返回有效回复")
	}

	storedContent := formatStoredUserContent(userContent, imageDataURL)
	userMessage := model.ChatMessage{
		Role:      "user",
		Content:   storedContent,
		Actions:   []string{},
		CreatedAt: now.UnixMilli(),
	}
	assistantMessage := model.ChatMessage{
		Role:      "assistant",
		Content:   replyText,
		Actions:   actions,
		CreatedAt: time.Now().In(s.location).UnixMilli(),
	}

	saveCtx, saveCancel := context.WithTimeout(context.WithoutCancel(ctx), chatSaveTimeout)
	defer saveCancel()

	err = s.database.WithContext(saveCtx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&userMessage).Error; err != nil {
			return err
		}
		return tx.Create(&assistantMessage).Error
	})
	if err != nil {
		return ChatExchange{}, err
	}

	return ChatExchange{
		UserMessage:      userMessage,
		AssistantMessage: assistantMessage,
	}, nil
}

func (s *ChatService) callLLM(ctx context.Context, messages []llmMessage, includeTools bool) (llmMessage, error) {
	payload := llmChatRequest{
		Model:    s.llm.Model,
		Messages: messages,
	}
	if includeTools {
		payload.Tools = chatTools
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return llmMessage{}, err
	}

	endpoint := s.llm.BaseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return llmMessage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.llm.APIKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return llmMessage{}, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return llmMessage{}, err
	}

	if resp.StatusCode >= http.StatusBadRequest {
		var parsed llmChatResponse
		if json.Unmarshal(respBody, &parsed) == nil && parsed.Error != nil && parsed.Error.Message != "" {
			return llmMessage{}, fmt.Errorf("LLM 接口错误 (%d): %s", resp.StatusCode, parsed.Error.Message)
		}
		snippet := strings.TrimSpace(string(respBody))
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		return llmMessage{}, fmt.Errorf("LLM 接口错误 (%d): %s", resp.StatusCode, snippet)
	}

	var parsed llmChatResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return llmMessage{}, fmt.Errorf("LLM 响应解析失败 (%d): %w", resp.StatusCode, err)
	}

	if len(parsed.Choices) == 0 {
		return llmMessage{}, errors.New("LLM 未返回候选回复")
	}

	return parsed.Choices[0].Message, nil
}

func (s *ChatService) executeTool(ctx context.Context, call llmFunctionCall) (string, string) {
	switch call.Name {
	case "save_record":
		return s.toolSaveRecord(ctx, call.Arguments)
	case "list_records":
		return s.toolListRecords(ctx, call.Arguments)
	case "delete_record":
		return s.toolDeleteRecord(ctx, call.Arguments)
	default:
		return marshalToolResult(map[string]any{
			"ok":    false,
			"error": "未知工具",
		}), ""
	}
}

func (s *ChatService) toolSaveRecord(ctx context.Context, rawArgs string) (string, string) {
	var input model.Record
	if err := json.Unmarshal([]byte(rawArgs), &input); err != nil {
		return marshalToolResult(map[string]any{
			"ok":    false,
			"error": "参数格式错误",
		}), ""
	}

	record, valid := s.recordService.PrepareRecord(input)
	if !valid {
		return marshalToolResult(map[string]any{
			"ok":    false,
			"error": "记录类型或字段无效",
		}), ""
	}

	summary := formatRecordSummary(record)

	recordedAt := time.Now().In(s.location)
	record.RecordedAt = recordedAt.UnixMilli()

	var err error
	if record.Kind == model.RecordWeight {
		err = s.recordService.SaveWeight(ctx, record, recordedAt)
	} else {
		err = s.database.WithContext(ctx).Create(&record).Error
	}

	if err != nil {
		return marshalToolResult(map[string]any{
			"ok":    false,
			"error": "写入数据库失败",
		}), ""
	}

	return marshalToolResult(map[string]any{
		"ok":      true,
		"summary": summary,
	}), summary
}

func (s *ChatService) toolListRecords(ctx context.Context, rawArgs string) (string, string) {
	var args struct {
		Days int              `json:"days"`
		Kind model.RecordKind `json:"kind"`
	}
	if strings.TrimSpace(rawArgs) != "" {
		if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
			return marshalToolResult(map[string]any{
				"ok":    false,
				"error": "查询参数格式错误",
			}), ""
		}
	}

	days := args.Days
	if days <= 0 {
		days = defaultListDays
	}
	if days > maxListDays {
		days = maxListDays
	}

	now := time.Now().In(s.location)
	since := now.AddDate(0, 0, -days).UnixMilli()

	query := s.database.WithContext(ctx).Where("recorded_at >= ?", since)
	if args.Kind >= model.RecordWeight && args.Kind <= model.RecordNutrition {
		query = query.Where("kind = ?", args.Kind)
	}

	var rows []model.Record
	err := query.Order("recorded_at DESC, id DESC").Limit(maxListRecords).Find(&rows).Error
	if err != nil {
		return marshalToolResult(map[string]any{
			"ok":    false,
			"error": "查询数据库失败",
		}), ""
	}

	type recordItem struct {
		model.Record
		RecordDate string `json:"recordDate"`
	}

	items := make([]recordItem, len(rows))
	for i, row := range rows {
		items[i] = recordItem{
			Record:     row,
			RecordDate: time.UnixMilli(row.RecordedAt).In(s.location).Format(time.DateOnly),
		}
	}

	return marshalToolResult(map[string]any{
		"ok":      true,
		"records": items,
	}), ""
}

func (s *ChatService) toolDeleteRecord(ctx context.Context, rawArgs string) (string, string) {
	var args struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil || args.ID <= 0 {
		return marshalToolResult(map[string]any{
			"ok":    false,
			"error": "记录 ID 无效",
		}), ""
	}

	var existing model.Record
	result := s.database.WithContext(ctx).Clauses(clause.Returning{}).Delete(&existing, args.ID)
	if result.Error != nil {
		return marshalToolResult(map[string]any{
			"ok":    false,
			"error": "删除记录失败",
		}), ""
	}
	if result.RowsAffected == 0 {
		return marshalToolResult(map[string]any{
			"ok":    false,
			"error": "记录不存在",
		}), ""
	}

	summary := formatDeleteSummary(existing)
	return marshalToolResult(map[string]any{
		"ok":      true,
		"summary": summary,
	}), summary
}

func buildUserMessage(content, imageDataURL string) llmMessage {
	if imageDataURL == "" {
		return llmMessage{
			Role:    "user",
			Content: content,
		}
	}

	prompt := strings.TrimSpace(content)
	if prompt == "" {
		prompt = "请识别图片中的体重、训练或饮食信息，如明确则调用 save_record 记录。"
	}

	return llmMessage{
		Role: "user",
		Content: []llmContentPart{
			{
				Type: "text",
				Text: prompt,
			},
			{
				Type: "image_url",
				ImageURL: &llmImageURL{
					URL: imageDataURL,
				},
			},
		},
	}
}

func formatStoredUserContent(content, imageDataURL string) string {
	if imageDataURL == "" {
		return content
	}
	if strings.TrimSpace(content) == "" {
		return "[图片]"
	}
	return content + "\n[图片]"
}

func messageText(content any) string {
	switch value := content.(type) {
	case string:
		return value
	case []any:
		parts := make([]string, 0, len(value))
		for _, item := range value {
			part, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if partType, _ := part["type"].(string); partType != "text" {
				continue
			}
			if text, _ := part["text"].(string); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, "\n")
	default:
		return ""
	}
}

func formatDeleteSummary(record model.Record) string {
	switch record.Kind {
	case model.RecordWeight:
		return fmt.Sprintf("删除体重 %g kg", record.Kilograms)
	case model.RecordTraining:
		return fmt.Sprintf("删除训练 %s", record.Exercise)
	case model.RecordNutrition:
		return fmt.Sprintf("删除饮食 %s", mealLabels[record.Meal])
	default:
		return fmt.Sprintf("删除记录 #%d", record.ID)
	}
}

func formatRecordSummary(record model.Record) string {
	switch record.Kind {
	case model.RecordWeight:
		return fmt.Sprintf("记录体重 %g kg", record.Kilograms)
	case model.RecordTraining:
		loadText := ""
		if record.LoadKilograms != nil {
			loadText = fmt.Sprintf(" · %g kg", *record.LoadKilograms)
		}
		return fmt.Sprintf("记录训练 %s %d 组 × %d 次%s", record.Exercise, record.SetCount, record.RepetitionsPerSet, loadText)
	case model.RecordNutrition:
		return fmt.Sprintf("记录饮食 %s · %s", mealLabels[record.Meal], record.Description)
	default:
		return ""
	}
}

func buildSystemPrompt(now time.Time) string {
	weekdays := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	return fmt.Sprintf(
		"你是 Forma 的个人健身、体重与饮食助手（当前东八区时间：%s %s）。\n"+
			"规则：\n"+
			"1. 用户描述体重、训练动作或饮食，或发送体重秤/体脂秤/餐食图片时，调用 save_record 保存；一句话或一张图包含多项内容时可连续多次调用。图片模糊或无法确认数值时直接向用户确认，不要猜数字。\n"+
			"2. 用户询问历史记录、体重变化、训练对比或饮食回顾时，先调用 list_records 查询真实数据再回答，不要编造数据。\n"+
			"3. 用户要求删除误记或测试记录时，先调用 list_records 找到对应 id，再调用 delete_record 删除。\n"+
			"4. save_record 参数约定：kind 1=体重(kilograms)、2=训练(exercise, setCount, repetitionsPerSet, loadKilograms 可选)、3=饮食(meal: 1早餐/2午餐/3晚餐/4加餐, description)。\n"+
			"5. 用简洁自然的中文回复，直接给结论和可执行建议。",
		now.Format("2006-01-02 15:04"),
		weekdays[now.Weekday()],
	)
}

func marshalToolResult(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return `{"ok":false,"error":"序列化失败"}`
	}
	return string(raw)
}

var chatTools = []any{
	map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "save_record",
			"description": "保存一条体重、训练或饮食记录。同日体重会自动更新当天的最新体重。",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"kind": map[string]any{
						"type":        "integer",
						"enum":        []int{1, 2, 3},
						"description": "记录类型：1=体重，2=训练，3=饮食",
					},
					"kilograms": map[string]any{
						"type":        "number",
						"description": "体重（kg），kind=1 时必填且大于 0",
					},
					"exercise": map[string]any{
						"type":        "string",
						"description": "训练动作名称，kind=2 时必填",
					},
					"setCount": map[string]any{
						"type":        "integer",
						"description": "组数，kind=2 时必填且为正整数",
					},
					"repetitionsPerSet": map[string]any{
						"type":        "integer",
						"description": "每组次数，kind=2 时必填且为正整数",
					},
					"loadKilograms": map[string]any{
						"type":        "number",
						"description": "负重（kg），kind=2 时选填，自重或无负重可填 0 或省略",
					},
					"meal": map[string]any{
						"type":        "integer",
						"enum":        []int{1, 2, 3, 4},
						"description": "餐次，kind=3 时必填：1=早餐，2=午餐，3=晚餐，4=加餐",
					},
					"description": map[string]any{
						"type":        "string",
						"description": "饮食内容，kind=3 时必填",
					},
				},
				"required": []string{"kind"},
			},
		},
	},
	map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "list_records",
			"description": "查询最近的体重、训练或饮食记录，用于统计、回顾和给出建议。",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"days": map[string]any{
						"type":        "integer",
						"description": "查询最近多少天，默认 30",
					},
					"kind": map[string]any{
						"type":        "integer",
						"enum":        []int{1, 2, 3},
						"description": "可选过滤类型：1=体重，2=训练，3=饮食",
					},
				},
			},
		},
	},
	map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        "delete_record",
			"description": "按记录 ID 删除一条误记或不需要的体重、训练或饮食记录。",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{
						"type":        "integer",
						"description": "要删除的记录数字 ID（可通过 list_records 获取）",
					},
				},
				"required": []string{"id"},
			},
		},
	},
}
