package planner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompileIdleClickerAsksHighImpactQuestions(t *testing.T) {
	plan := Compile(Request{Prompt: "make an idle clicker game in react, use trees as a theme"})
	if plan.TaskKind != TaskGreenfieldFrontendGame {
		t.Fatalf("task kind = %s", plan.TaskKind)
	}
	if !plan.HasClarifyingQuestions() {
		t.Fatal("expected clarification questions")
	}
	if got := plan.Slots.Framework; got != "react" {
		t.Fatalf("framework = %q want react", got)
	}
	if got := plan.Slots.Theme; got != "forest" {
		t.Fatalf("theme = %q want forest", got)
	}
	if len(plan.WorkOrders) < 4 {
		t.Fatalf("expected work orders, got %d", len(plan.WorkOrders))
	}
	prompt := plan.ClarificationPrompt()
	if !strings.Contains(strings.ToLower(prompt), "standalone app") || !strings.Contains(strings.ToLower(prompt), "persist") {
		t.Fatalf("clarification prompt missing core questions: %q", prompt)
	}
}

func TestCompileUseDefaultsSuppressesQuestions(t *testing.T) {
	plan := Compile(Request{Prompt: "make an idle clicker game in react, use trees as a theme, use defaults"})
	if plan.HasClarifyingQuestions() {
		t.Fatal("expected questions to be suppressed when defaults are allowed")
	}
	if plan.Slots.ProjectMode == "" || plan.Slots.Persistence == "" {
		t.Fatalf("expected defaults to populate slots: %+v", plan.Slots)
	}
}

func TestCompileRepoBugfixUsesEvidenceMode(t *testing.T) {
	cwd := t.TempDir()
	writeFile(t, filepath.Join(cwd, "go.mod"), "module demo")
	writeFile(t, filepath.Join(cwd, "internal", "app", "app.go"), "package app\n")
	plan := Compile(Request{
		Prompt:  "fix the failing tests in internal/app and keep the patch minimal",
		WorkDir: cwd,
	})
	if plan.TaskKind != TaskTestRepair {
		t.Fatalf("task kind = %s want %s", plan.TaskKind, TaskTestRepair)
	}
	if plan.HasClarifyingQuestions() {
		t.Fatal("did not expect clarification questions for a concrete repo bugfix")
	}
	if plan.Fingerprint.ExistingRepo != true {
		t.Fatal("expected repo fingerprint")
	}
	if len(plan.WorkOrders) == 0 || plan.WorkOrders[0].ID != "test-repro" {
		t.Fatalf("unexpected work orders: %+v", plan.WorkOrders)
	}
}

func TestCompileBlogPhaseZeroUsesBlueprintScaffoldPlan(t *testing.T) {
	cwd := t.TempDir()
	writeFile(t, filepath.Join(cwd, ".git", "keep"), "")
	writeFile(t, filepath.Join(cwd, "README.md"), "# Koko Blog\n\nBuilt with React 19 + TypeScript + Vite + pnpm.\n")
	writeFile(t, filepath.Join(cwd, "TODO.md"), "## Phase 0: Foundation\n- Set up Vite + React + TypeScript project structure\n")

	plan := Compile(Request{
		Prompt:  "Read the README.md for the idea and perform Phase 0 from TODO.md as one batch.",
		WorkDir: cwd,
	})

	if plan.TaskKind != TaskGreenfieldFrontendApp {
		t.Fatalf("task kind = %s want %s", plan.TaskKind, TaskGreenfieldFrontendApp)
	}
	if plan.HasClarifyingQuestions() {
		t.Fatal("did not expect clarification questions for a blueprint-guided phase request")
	}
	if got := plan.Slots.ProjectMode; got != "repo_scaffold" {
		t.Fatalf("project mode = %q want repo_scaffold", got)
	}
	if got := plan.Slots.Framework; got != "react" {
		t.Fatalf("framework = %q want react", got)
	}
	if got := plan.Slots.Runtime; got != "vite" {
		t.Fatalf("runtime = %q want vite", got)
	}
	if got := plan.Slots.Scope; got != "phase_0_foundation" {
		t.Fatalf("scope = %q want phase_0_foundation", got)
	}
	if got := plan.Slots.TargetSurface; got != "" {
		t.Fatalf("target surface = %q want empty", got)
	}
	if len(plan.WorkOrders) == 0 || plan.WorkOrders[0].ID != "phase-0-baseline" {
		t.Fatalf("unexpected work orders: %+v", plan.WorkOrders)
	}
}

func TestCompileBlogPhaseOnePrefersPhaseOneScopeWhenPhaseZeroIsReferenced(t *testing.T) {
	cwd := t.TempDir()
	writeFile(t, filepath.Join(cwd, ".git", "keep"), "")
	writeFile(t, filepath.Join(cwd, "README.md"), "# Koko Blog\n\nBuilt with React 19 + TypeScript + Vite + pnpm.\n")
	writeFile(t, filepath.Join(cwd, "TODO.md"), "## Phase 1: Core UI Infrastructure\n- Build theme and layout shell\n")
	writeFile(t, filepath.Join(cwd, "package.json"), `{"name":"koko-blog","dependencies":{"react":"19.0.0"},"devDependencies":{"vite":"6.0.0","typescript":"5.0.0"}}`)
	writeFile(t, filepath.Join(cwd, "tsconfig.json"), "{}")

	plan := Compile(Request{
		Prompt:  "Read the README.md for the idea and perform Phase 1 from TODO.md as one batch. Keep Phase 0 baseline intact.",
		WorkDir: cwd,
	})

	if got := plan.Slots.Scope; got != "phase_1_core_ui" {
		t.Fatalf("scope = %q want phase_1_core_ui", got)
	}
	if len(plan.WorkOrders) == 0 || plan.WorkOrders[0].ID != "phase-1-theme" {
		t.Fatalf("unexpected work orders: %+v", plan.WorkOrders)
	}
}

func TestCompileSplitBlogPhaseOneStepStillUsesBlueprintPlan(t *testing.T) {
	cwd := t.TempDir()
	writeFile(t, filepath.Join(cwd, ".git", "keep"), "")
	writeFile(t, filepath.Join(cwd, "README.md"), "# Koko Blog\n\nBuilt with React 19 + TypeScript + Vite + pnpm.\n")
	writeFile(t, filepath.Join(cwd, "TODO.md"), "## Phase 1: Core UI Infrastructure\n- Build theme and layout shell\n")

	plan := Compile(Request{
		Prompt:  "Work in /tmp/koko. Continue Phase 1 step A only: the synthwave theme system. Create or repair only src/styles/synthwave.css.",
		WorkDir: cwd,
	})

	if plan.TaskKind != TaskGreenfieldFrontendApp {
		t.Fatalf("task kind = %s want %s", plan.TaskKind, TaskGreenfieldFrontendApp)
	}
	if got := plan.Slots.Scope; got != "phase_1_core_ui" {
		t.Fatalf("scope = %q want phase_1_core_ui", got)
	}
	if plan.HasClarifyingQuestions() {
		t.Fatal("did not expect clarification questions for a split blueprint phase request")
	}
	if len(plan.WorkOrders) == 0 || plan.WorkOrders[0].ID != "phase-1-theme" {
		t.Fatalf("unexpected work orders: %+v", plan.WorkOrders)
	}
}

func TestCompileSplitBlogPhaseOneStepUsesBlueprintPlanWithoutDocs(t *testing.T) {
	cwd := t.TempDir()

	plan := Compile(Request{
		Prompt:  "Work in /tmp/koko. Continue Phase 1 step A only: finish src/styles/synthwave.css and remove DELTA_ARCHITECT_PLACEHOLDER. Return only one complete whole-file listing for src/styles/synthwave.css.",
		WorkDir: cwd,
	})

	if plan.TaskKind != TaskGreenfieldFrontendApp {
		t.Fatalf("task kind = %s want %s", plan.TaskKind, TaskGreenfieldFrontendApp)
	}
	if got := plan.Slots.Scope; got != "phase_1_core_ui" {
		t.Fatalf("scope = %q want phase_1_core_ui", got)
	}
	if len(plan.WorkOrders) == 0 || plan.WorkOrders[0].ID != "phase-1-theme" {
		t.Fatalf("unexpected work orders: %+v", plan.WorkOrders)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
