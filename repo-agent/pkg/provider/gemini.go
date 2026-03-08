package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type GeminiProvider struct {
	apiKey string
	client *http.Client
}

func NewGeminiProvider() (*GeminiProvider, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY not set")
	}
	return &GeminiProvider{
		apiKey: apiKey,
		client: &http.Client{},
	}, nil
}

// --- Request types ---

type geminiRequest struct {
	SystemInstruction *geminiSystemInstruction `json:"system_instruction,omitempty"`
	Contents          []geminiContent          `json:"contents"`
	Tools             []geminiToolDef          `json:"tools,omitempty"`
}

type geminiSystemInstruction struct {
	Parts []geminiPart `json:"parts"`
}

type geminiContent struct {
	Role  string       `json:"role"` // "user" or "model"
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	// text part
	Text string `json:"text,omitempty"`
	// tool call part (model -> user)
	FunctionCall *geminiFunctionCall `json:"functionCall,omitempty"`
	// tool result part (user -> model)
	FunctionResponse *geminiFunctionResponse `json:"functionResponse,omitempty"`
}

type geminiFunctionCall struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

type geminiFunctionResponse struct {
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type geminiToolDef struct {
	FunctionDeclarations []geminiFunctionDecl `json:"functionDeclarations"`
}

type geminiFunctionDecl struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// --- Response types ---

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
}

// --- Chat ---

func (p *GeminiProvider) Chat(
	ctx context.Context,
	messages []Message,
	tools []ToolDefinition,
	model string,
	options map[string]any,
) (*LLMResponse, error) {

	var systemInstruction *geminiSystemInstruction
	var contents []geminiContent

	for _, m := range messages {
		// Gemini uses system_instruction separately
		if m.Role == "system" {
			systemInstruction = &geminiSystemInstruction{
				Parts: []geminiPart{{Text: m.Content}},
			}
			continue
		}

		// Tool result: role "tool" -> Gemini expects role "user" with functionResponse part
		if m.Role == "tool" {
			contents = append(contents, geminiContent{
				Role: "user",
				Parts: []geminiPart{
					{
						FunctionResponse: &geminiFunctionResponse{
							Name:     findToolName(contents, m.ToolCallID),
							Response: map[string]any{"result": m.Content},
						},
					},
				},
			})
			continue
		}

		// Assistant message with tool calls -> role "model" with functionCall parts
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			var parts []geminiPart
			if m.Content != "" {
				parts = append(parts, geminiPart{Text: m.Content})
			}
			for _, tc := range m.ToolCalls {
				parts = append(parts, geminiPart{
					FunctionCall: &geminiFunctionCall{
						Name: tc.Name,
						Args: tc.Arguments,
					},
				})
			}
			contents = append(contents, geminiContent{Role: "model", Parts: parts})
			continue
		}

		// Map roles: "assistant" -> "model"
		role := m.Role
		if role == "assistant" {
			role = "model"
		}

		contents = append(contents, geminiContent{
			Role:  role,
			Parts: []geminiPart{{Text: m.Content}},
		})
	}

	// Build tools
	var geminiTools []geminiToolDef
	if len(tools) > 0 {
		var decls []geminiFunctionDecl
		for _, t := range tools {
			decls = append(decls, geminiFunctionDecl{
				Name:        t.Function.Name,
				Description: t.Function.Description,
				Parameters:  t.Function.Parameters,
			})
		}
		geminiTools = []geminiToolDef{{FunctionDeclarations: decls}}
	}

	reqBody := geminiRequest{
		SystemInstruction: systemInstruction,
		Contents:          contents,
		Tools:             geminiTools,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		model, p.apiKey,
	)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gemini API error: %s — %s", resp.Status, string(body))
	}

	var geminiResp geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return nil, err
	}

	if len(geminiResp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates in Gemini response")
	}

	result := &LLMResponse{}
	for _, part := range geminiResp.Candidates[0].Content.Parts {
		if part.Text != "" {
			result.Content += part.Text
		}
		if part.FunctionCall != nil {
			result.ToolCalls = append(result.ToolCalls, ToolCall{
				ID:        part.FunctionCall.Name, // Gemini has no ID, use name
				Name:      part.FunctionCall.Name,
				Arguments: part.FunctionCall.Args,
			})
		}
	}

	return result, nil
}

// findToolName looks back through contents to find the tool name for a given call ID.
// Gemini doesn't have tool call IDs so we match by position.
func findToolName(contents []geminiContent, toolCallID string) string {
	// Walk backwards to find the last model message with a functionCall
	for i := len(contents) - 1; i >= 0; i-- {
		for _, part := range contents[i].Parts {
			if part.FunctionCall != nil {
				if part.FunctionCall.Name == toolCallID {
					return part.FunctionCall.Name
				}
			}
		}
	}
	return toolCallID // fallback
}
