// Package letta 调用单个 Letta Agent 的非流式消息接口
package letta

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

const requestTimeout = 45 * time.Second

// ErrBusy 表示同一 Agent 仍在处理上一条请求
var ErrBusy = errors.New("Letta Agent 正在处理上一条请求")

// Client 向配置中的一个 Agent 提问
type Client struct {
	messageURL string
	http       *http.Client
	inFlight   atomic.Bool
}

// NewClient 使用已校验的消息接口地址创建客户端
func NewClient(messageURL string) *Client {
	return &Client{
		messageURL: messageURL,
		http:       &http.Client{Timeout: requestTimeout},
	}
}

// Image 保存已校验的图片类型和原始字节
type Image struct {
	MediaType string `json:"media_type"`
	Data      []byte `json:"data"`
}

// Ask 发送文字及可选图片，并提取可直接回复的助手正文
func (c *Client) Ask(question string, images ...Image) (string, error) {
	// Letta 要求等待同一 Agent 的上一条请求完成才能发送下一条
	if !c.inFlight.CompareAndSwap(false, true) {
		return "", ErrBusy
	}
	defer c.inFlight.Store(false)

	payload := messageRequest{Messages: []userMessage{{
		Role:    "user",
		Content: questionContent(question, images),
	}}}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("编码 Letta 请求：%w", err)
	}
	resp, err := c.http.Post(c.messageURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("发送 Letta 请求：%w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Letta 返回 HTTP %d", resp.StatusCode)
	}
	var result messageResponse
	if err := json.UnmarshalRead(resp.Body, &result); err != nil {
		return "", fmt.Errorf("解码 Letta 响应：%w", err)
	}
	return result.answer()
}

type messageRequest struct {
	Messages  []userMessage `json:"messages"`
	Streaming bool          `json:"streaming"`
}

type userMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type contentPart struct {
	Type   string       `json:"type"`
	Text   string       `json:"text,omitempty"`
	Source *imageSource `json:"source,omitzero"`
}

type imageSource struct {
	Type   string `json:"type"`
	Detail string `json:"detail"`
	Image
}

// questionContent 为文字沿用字符串格式，带图时使用 Letta 的内容段格式
func questionContent(question string, images []Image) any {
	if len(images) == 0 {
		return question
	}

	parts := make([]contentPart, 0, len(images)+1)
	for _, image := range images {
		parts = append(parts, contentPart{
			Type: "image",
			Source: &imageSource{
				Type:   "base64",
				Detail: "high",
				Image:  image,
			},
		})
	}
	// 同一 Agent 保留此前的图片，明确本次问题使用当前附图
	return append(parts, contentPart{Type: "text", Text: "请根据本条消息附带的图片回答。\n" + question})
}

type messageResponse struct {
	Messages []struct {
		Type    string         `json:"message_type"`
		Content jsontext.Value `json:"content"`
	} `json:"messages"`
	Stop struct {
		Reason string `json:"stop_reason"`
	} `json:"stop_reason"`
}

func (r messageResponse) answer() (string, error) {
	paragraphs := []string{}
	for _, msg := range r.Messages {
		if msg.Type != "assistant_message" {
			continue
		}
		text, err := assistantText(msg.Content)
		if err != nil {
			return "", fmt.Errorf("读取 Letta 助手正文：%w", err)
		}
		if text = strings.TrimSpace(text); text != "" {
			paragraphs = append(paragraphs, text)
		}
	}
	if len(paragraphs) == 0 {
		return "", fmt.Errorf("Letta 未返回助手正文（终止原因：%s）", r.Stop.Reason)
	}
	return strings.Join(paragraphs, "\n"), nil
}

// assistantText 读取纯字符串或内容数组中的文本段
func assistantText(content jsontext.Value) (string, error) {
	switch content.Kind() {
	case jsontext.KindString:
		var text string
		err := json.Unmarshal(content, &text)
		return text, err
	case jsontext.KindBeginArray:
		var parts []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}
		if err := json.Unmarshal(content, &parts); err != nil {
			return "", err
		}
		var text strings.Builder
		for _, part := range parts {
			if part.Type == "text" {
				text.WriteString(part.Text)
			}
		}
		return text.String(), nil
	default:
		return "", errors.New("助手正文必须是字符串或内容数组")
	}
}
