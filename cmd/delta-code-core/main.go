package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/sleepyeldrazi/delta-code-core/internal/planner"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "plan":
		runPlan(os.Args[2:])
	default:
		printUsage()
		os.Exit(1)
	}
}

func runPlan(args []string) {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	prompt := fs.String("prompt", "", "user request to compile into a bounded plan")
	workDir := fs.String("workdir", "", "optional repo or workspace to fingerprint")
	format := fs.String("format", "markdown", "output format: markdown, json, brief, or context")
	_ = fs.Parse(args)

	if strings.TrimSpace(*prompt) == "" && fs.NArg() > 0 {
		*prompt = strings.Join(fs.Args(), " ")
	}
	if strings.TrimSpace(*prompt) == "" {
		log.Fatal("plan requires --prompt")
	}

	plan := planner.Compile(planner.Request{
		Prompt:  *prompt,
		WorkDir: strings.TrimSpace(*workDir),
	})

	switch strings.ToLower(strings.TrimSpace(*format)) {
	case "json":
		data, err := json.MarshalIndent(plan, "", "  ")
		if err != nil {
			log.Fatalf("marshal plan: %v", err)
		}
		fmt.Println(string(data))
	case "brief":
		fmt.Println(plan.ExecutionBrief())
	case "context":
		fmt.Println(plan.SystemContext())
	default:
		fmt.Println(plan.Markdown())
	}
}

func printUsage() {
	fmt.Println(`delta-code-core

Usage:
  delta-code-core plan --prompt "fix the failing tests" --workdir /path/to/repo

Formats:
  markdown  Human-readable plan
  json      Raw plan IR
  brief     Short execution brief
  context   Full system context payload`)
}
