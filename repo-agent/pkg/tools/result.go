package tools

type ToolResult struct {
	ForLLM  string
	ForUser string
	Diff    string
	Silent  bool
	IsError bool
	Err     error
}
