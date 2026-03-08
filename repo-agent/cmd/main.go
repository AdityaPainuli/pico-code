package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/adityapainuli/pico-code/repo-agent/pkg/agents"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/provider"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/tools"
	"github.com/adityapainuli/pico-code/repo-agent/pkg/ui"
)

func printBanner() {
	fmt.Println()
	fmt.Printf("%s%s  pico-code%s %srepo-agent v0.1%s\n", ui.Bold, ui.ColorWhite, ui.ColorReset, ui.ColorGray, ui.ColorReset)
	fmt.Printf("%s  AI-powered repository agent%s\n", ui.ColorGray, ui.ColorReset)
	fmt.Println()
}

func printDivider() {
	fmt.Printf("%s%s%s\n", ui.ColorGray, strings.Repeat("─", 60), ui.ColorReset)
}

func printStep(icon, label, detail string, color string) {
	fmt.Printf("%s%s%s  %s%s%s  %s%s%s\n",
		color, icon, ui.ColorReset,
		ui.Bold, label, ui.ColorReset,
		ui.ColorGray, detail, ui.ColorReset,
	)
}

func printToolCall(name string, args map[string]any) {
	// Format args as short key=value pairs
	var parts []string
	for k, v := range args {
		val := fmt.Sprintf("%v", v)
		if len(val) > 40 {
			val = val[:40] + "..."
		}
		parts = append(parts, fmt.Sprintf("%s=%s%s%s", ui.ColorGray+k+ui.ColorReset, ui.ColorCyan, val, ui.ColorReset))
	}
	argsStr := strings.Join(parts, "  ")
	fmt.Printf("  %s●%s  %s%s%s  %s\n",
		ui.Blue, ui.ColorReset,
		ui.Bold+ui.ColorWhite, name, ui.ColorReset,
		argsStr,
	)
}

func printSuccess(msg string) {
	fmt.Printf("  %s✓%s  %s%s%s\n", ui.ColorGreen, ui.ColorReset, ui.ColorGray, msg, ui.ColorReset)
}

func printError(msg string) {
	fmt.Printf("  %s✗%s  %s%s%s\n", ui.ColorRed, ui.ColorReset, ui.ColorGray, msg, ui.ColorReset)
}

func printFinalOutput(content string, iterations int, duration time.Duration) {
	fmt.Println()
	printDivider()
	fmt.Printf("%s%s  Result%s\n\n", ui.Bold, ui.ColorWhite, ui.ColorReset)
	if content != "" {
		fmt.Printf("%s%s%s\n", ui.ColorWhite, content, ui.ColorReset)
	} else {
		fmt.Printf("%sNo output generated%s\n", ui.ColorGray, ui.ColorReset)
	}
	fmt.Println()
	printDivider()
	fmt.Printf("%s  %d tool calls · %s%s\n",
		ui.ColorGray,
		iterations,
		duration.Round(time.Millisecond),
		ui.ColorReset,
	)
	fmt.Println()
}

func usage() {
	fmt.Fprintf(os.Stderr, "%s%sUsage:%s\n", ui.Bold, ui.ColorWhite, ui.ColorReset)
	fmt.Fprintf(os.Stderr, "  repo-agent [flags] \"your task here\"\n\n")
	fmt.Fprintf(os.Stderr, "%s%sFlags:%s\n", ui.Bold, ui.ColorWhite, ui.ColorReset)
	fmt.Fprintf(os.Stderr, "  -p, --provider   LLM provider: claude, openai, gemini (default: claude)\n")
	fmt.Fprintf(os.Stderr, "  -m, --model      Model override (uses provider default if not set)\n")
	fmt.Fprintf(os.Stderr, "  -r, --root       Repo root directory (default: .)\n")
	fmt.Fprintf(os.Stderr, "  -i, --max-iter   Max iterations (default: 15)\n\n")
	fmt.Fprintf(os.Stderr, "%s%sExamples:%s\n", ui.Bold, ui.ColorWhite, ui.ColorReset)
	fmt.Fprintf(os.Stderr, "  repo-agent \"add logging to search repo tool\"\n")
	fmt.Fprintf(os.Stderr, "  repo-agent -p openai \"refactor the registry package\"\n")
	fmt.Fprintf(os.Stderr, "  repo-agent -p gemini -m gemini-2.5-pro \"write tests for tools\"\n")
	fmt.Fprintf(os.Stderr, "  repo-agent -p claude -m claude-opus-4-5 \"fix the bug in runner.go\"\n\n")
}

var providerDefaults = map[string]string{
	"claude": "claude-sonnet-4-5",
	"openai": "gpt-5",
	"gemini": "gemini-2.5-pro",
}

func main() {
	providerFlag := flag.String("p", "claude", "LLM provider (claude, openai, gemini)")
	flag.StringVar(providerFlag, "provider", "claude", "LLM provider (claude, openai, gemini)")

	modelFlag := flag.String("m", "", "Model override")
	flag.StringVar(modelFlag, "model", "", "Model override")

	rootFlag := flag.String("r", ".", "Repo root directory")
	flag.StringVar(rootFlag, "root", ".", "Repo root directory")

	flag.Usage = usage
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		usage()
		os.Exit(1)
	}

	task := args[0]
	root := *rootFlag

	// Resolve model
	model := *modelFlag
	if model == "" {
		def, ok := providerDefaults[*providerFlag]
		if !ok {
			fmt.Printf("%sUnknown provider: %s%s\n", ui.ColorRed, *providerFlag, ui.ColorReset)
			fmt.Printf("%sAvailable: claude, openai, gemini%s\n", ui.ColorGray, ui.ColorReset)
			os.Exit(1)
		}
		model = def
	}

	printBanner()
	printDivider()
	fmt.Printf("%s  Task%s    %s\n", ui.ColorGray, ui.ColorReset, task)
	fmt.Printf("%s  Provider%s %s%s%s · %s%s%s\n",
		ui.ColorGray, ui.ColorReset,
		ui.Bold+ui.ColorWhite, *providerFlag, ui.ColorReset,
		ui.ColorGray, model, ui.ColorReset,
	)
	fmt.Printf("%s  Root%s    %s\n", ui.ColorGray, ui.ColorReset, root)
	printDivider()
	fmt.Println()

	// Build provider
	var llm provider.LLMProvider
	var err error

	printStep("◆", "Initializing", *providerFlag+" provider", ui.Blue)

	switch *providerFlag {
	case "claude":
		llm, err = provider.NewClaudeProvider()
	case "openai":
		llm, err = provider.NewOpenAIProvider()
	case "gemini":
		llm, err = provider.NewGeminiProvider()
	default:
		printError("unknown provider: " + *providerFlag)
		os.Exit(1)
	}

	if err != nil {
		printError("provider init failed: " + err.Error())
		os.Exit(1)
	}
	printSuccess("provider ready")
	fmt.Println()

	// Build registry
	registry := tools.NewRegistry()
	registry.Registry(tools.NewSearchRepoTool(root))
	registry.Registry(tools.NewReadFileTool(root))
	registry.Registry(tools.NewWriteFileTool(root))
	registry.Registry(tools.NewListFilesTool(root))

	repoAgent := agents.NewRepoAgent(registry, llm, model)

	fmt.Println()

	start := time.Now()
	result, err := repoAgent.Run(context.Background(), task)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Println()
		printError("agent failed: " + err.Error())
		os.Exit(1)
	}

	printFinalOutput(result.Content, result.Iterations, elapsed)
}

// loggingRegistry wraps ToolRegistry to print each tool calltype loggingRegistry struct {
type loggingRegistry struct {
	*tools.ToolRegistry
}

func (r *loggingRegistry) Execute(ctx context.Context, name string, args map[string]any) *tools.ToolResult {
	// Format args nicely
	var parts []string
	for k, v := range args {
		val := fmt.Sprintf("%v", v)
		// For long content (like file writes), just show length
		if len(val) > 60 {
			val = fmt.Sprintf("[%d chars]", len(val))
		}
		val = strings.ReplaceAll(val, "\n", "↵")
		parts = append(parts, fmt.Sprintf("%s%s%s=%s%s%s",
			ui.ColorGray, k, ui.ColorReset,
			ui.ColorCyan, val, ui.ColorReset,
		))
	}
	fmt.Printf("  %s⟩%s %s%-14s%s %s\n",
		ui.Colorbold, ui.ColorReset,
		ui.Colorbold+ui.ColorWhite, name, ui.ColorReset,
		strings.Join(parts, "  "),
	)

	result := r.ToolRegistry.Execute(ctx, name, args)

	if result.IsError {
		msg := strings.ReplaceAll(result.ForLLM, "\n", " ")
		if len(msg) > 80 {
			msg = msg[:80] + "..."
		}
		fmt.Printf("  %s✗%s %s%s%s\n", ui.ColorRed, ui.ColorReset, ui.ColorGray, msg, ui.ColorReset)
	} else {
		msg := result.ForUser
		if msg == "" {
			msg = result.ForLLM
		}
		msg = strings.ReplaceAll(msg, "\n", " ")
		if len(msg) > 80 {
			msg = msg[:80] + "..."
		}
		fmt.Printf("  %s✓%s %s%s%s\n", ui.ColorGreen, ui.ColorReset, ui.ColorGray, msg, ui.ColorReset)
	}

	return result
}
