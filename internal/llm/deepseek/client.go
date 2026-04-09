// Package deepseek provides an LLM adapter for DeepSeek (OpenAI-compatible API).
package deepseek

import (
	"context"
	"fmt"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/warenikov/chat_bot/internal/domain"
	llmpkg "github.com/warenikov/chat_bot/internal/llm"
)

const defaultBaseURL = "https://api.deepseek.com"

// Client implements llm.Provider using the DeepSeek OpenAI-compatible API.
type Client struct {
	client openai.Client
	model  string
}

// New creates a DeepSeek client from a tenant LLM config.
func New(cfg domain.LLMConfig) (llmpkg.Provider, error) {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	c := openai.NewClient(
		option.WithAPIKey(cfg.APIKeyEncrypted), // caller is responsible for decrypting
		option.WithBaseURL(baseURL),
	)

	model := cfg.Model
	if model == "" {
		model = "deepseek-chat"
	}

	return &Client{client: c, model: model}, nil
}

// Name returns the provider identifier.
func (c *Client) Name() string { return "deepseek" }

// Chat sends a blocking chat request and returns the full response.
func (c *Client) Chat(ctx context.Context, req llmpkg.ChatRequest) (llmpkg.ChatResponse, error) {
	msgs := toOpenAIMessages(req.Messages)

	params := openai.ChatCompletionNewParams{
		Model:    c.model,
		Messages: msgs,
	}
	if req.MaxTokens > 0 {
		params.MaxTokens = openai.Int(int64(req.MaxTokens))
	}
	if req.Temperature > 0 {
		params.Temperature = openai.Float(req.Temperature)
	}

	resp, err := c.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return llmpkg.ChatResponse{}, fmt.Errorf("deepseek chat: %w", err)
	}
	if len(resp.Choices) == 0 {
		return llmpkg.ChatResponse{}, fmt.Errorf("deepseek: empty choices")
	}

	return llmpkg.ChatResponse{
		Content:      resp.Choices[0].Message.Content,
		InputTokens:  int(resp.Usage.PromptTokens),
		OutputTokens: int(resp.Usage.CompletionTokens),
		StopReason:   string(resp.Choices[0].FinishReason),
	}, nil
}

// ChatStream sends a chat request and streams response deltas.
func (c *Client) ChatStream(ctx context.Context, req llmpkg.ChatRequest) (<-chan llmpkg.StreamChunk, error) {
	msgs := toOpenAIMessages(req.Messages)

	params := openai.ChatCompletionNewParams{
		Model:    c.model,
		Messages: msgs,
	}
	if req.MaxTokens > 0 {
		params.MaxTokens = openai.Int(int64(req.MaxTokens))
	}
	if req.Temperature > 0 {
		params.Temperature = openai.Float(req.Temperature)
	}

	stream := c.client.Chat.Completions.NewStreaming(ctx, params)

	ch := make(chan llmpkg.StreamChunk, 32)
	go func() {
		defer close(ch)
		for stream.Next() {
			chunk := stream.Current()
			if len(chunk.Choices) > 0 {
				ch <- llmpkg.StreamChunk{Delta: chunk.Choices[0].Delta.Content}
			}
		}
		if err := stream.Err(); err != nil {
			ch <- llmpkg.StreamChunk{Err: err}
			return
		}
		ch <- llmpkg.StreamChunk{Done: true}
	}()

	return ch, nil
}

func toOpenAIMessages(msgs []llmpkg.Message) []openai.ChatCompletionMessageParamUnion {
	out := make([]openai.ChatCompletionMessageParamUnion, 0, len(msgs))
	for _, m := range msgs {
		switch m.Role {
		case "system":
			out = append(out, openai.SystemMessage(m.Content))
		case "assistant":
			out = append(out, openai.AssistantMessage(m.Content))
		default:
			out = append(out, openai.UserMessage(m.Content))
		}
	}
	return out
}
