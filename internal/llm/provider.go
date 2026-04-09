package llm

import "context"

// Message is a single turn in a conversation sent to an LLM.
type Message struct {
	Role    string // "system", "user", "assistant"
	Content string
}

// ChatRequest carries the prompt and generation parameters.
type ChatRequest struct {
	Messages    []Message
	MaxTokens   int
	Temperature float64
	Stop        []string
}

// ChatResponse is the LLM's reply to a ChatRequest.
type ChatResponse struct {
	Content      string
	InputTokens  int
	OutputTokens int
	StopReason   string
}

// StreamChunk is a single delta delivered during streaming.
type StreamChunk struct {
	Delta string
	Done  bool
	Err   error
}

// Provider is the interface that all LLM adapters must implement.
// Implementing a new provider only requires satisfying this interface
// and registering it with the Factory — no other code changes needed.
type Provider interface {
	// Chat sends a request and waits for the full response.
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
	// ChatStream sends a request and streams deltas over the returned channel.
	// The channel is closed when Done==true or Err!=nil.
	ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
	// Name returns the provider identifier (e.g. "deepseek", "openai").
	Name() string
}
