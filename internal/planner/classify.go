package planner

import (
	"fmt"
	"regexp"
	"strings"
)

func classifyTask(prompt string, fingerprint RepoFingerprint) TaskKind {
	lp := strings.ToLower(strings.TrimSpace(prompt))
	if isBlueprintPhasePrompt(lp) && (fingerprint.BlueprintDocs || containsAny(lp,
		"react", "vite", "typescript", "blog", "frontend",
		"src/styles/", "src/components/", "src/pages/",
		"synthwave.css", "layout.tsx", "header.tsx", "sidebar.tsx", "footer.tsx",
		"hero.tsx", "postcard.tsx", "postgrid.tsx", "homepage.tsx",
	)) {
		return TaskGreenfieldFrontendApp
	}
	if containsAny(lp, "failing test", "tests failing", "fix tests", "test failure", "test failures") {
		return TaskTestRepair
	}
	if containsAny(lp, "bug", "fix ", "error", "panic", "compile", "regression", "broken") {
		return TaskRepoBugfix
	}
	if containsAny(lp, "idle clicker", "incremental game") || (containsAny(lp, "game") && containsAny(lp, "react", "next", "vite", "browser", "frontend")) {
		return TaskGreenfieldFrontendGame
	}
	if containsAny(lp, "landing page", "dashboard", "marketing site", "single-page app", "web app") && !fingerprint.ExistingRepo {
		return TaskGreenfieldFrontendApp
	}
	if containsAny(lp, "component", "page", "screen", "ui", "sidebar", "navbar", "hero", "form") && (fingerprint.ExistingRepo || containsAny(lp, "react", "next", "vite", "tailwind", "css")) {
		return TaskUIFeatureAddition
	}
	if containsAny(lp, "create", "make", "build") && containsAny(lp, "react", "next", "vite", "frontend", "web") && !fingerprint.ExistingRepo {
		return TaskGreenfieldFrontendApp
	}
	return TaskGeneralCoding
}

func inferSlots(prompt string, fingerprint RepoFingerprint, kind TaskKind) Slots {
	lp := strings.ToLower(strings.TrimSpace(prompt))
	slots := Slots{
		Framework: frameworkFromPromptOrRepo(lp, fingerprint),
		Runtime:   runtimeFromPromptOrRepo(lp, fingerprint),
		Theme:     inferTheme(lp),
	}
	switch {
	case containsAny(lp, "perform phase 1", "implement phase 1", "continue phase 1", "phase 1 step", "phase1-step", "phase 1 from todo", "phase one"):
		slots.Scope = "phase_1_core_ui"
	case containsAny(lp, "perform phase 0", "implement phase 0", "continue phase 0", "phase 0 step", "phase0-step", "phase 0", "phase zero"):
		slots.Scope = "phase_0_foundation"
	}
	if containsAny(lp, "existing repo", "current repo", "inside this repo", "add to this repo") {
		slots.ProjectMode = "existing_repo"
	} else if containsAny(lp, "new app", "fresh app", "from scratch", "standalone app") {
		slots.ProjectMode = "new_app"
	}
	if containsAny(lp, "mobile-first", "mobile first") {
		slots.DeviceTarget = "mobile"
	} else if containsAny(lp, "desktop-first", "desktop first") {
		slots.DeviceTarget = "desktop"
	} else if containsAny(lp, "responsive", "desktop and mobile", "mobile and desktop", "both") {
		slots.DeviceTarget = "responsive_web"
	}
	switch {
	case containsAny(lp, "localstorage", "local storage", "persist progress", "save progress", "save state"):
		slots.Persistence = "local_storage"
	case containsAny(lp, "session only", "no persistence", "do not save", "no save"):
		slots.Persistence = "none"
	}
	if !strings.HasPrefix(slots.Scope, "phase_") {
		switch {
		case containsAny(lp, "production", "production-ish"):
			slots.Scope = "production_like"
		case containsAny(lp, "polished", "nice", "complete"):
			slots.Scope = "polished_demo"
		case containsAny(lp, "simple", "toy", "minimal"):
			slots.Scope = "simple_demo"
		}
	}
	switch {
	case containsAny(lp, "external assets", "use assets", "image assets"):
		slots.AssetPolicy = "external_assets"
	case containsAny(lp, "svg", "vector"):
		slots.AssetPolicy = "svg_ok"
	case containsAny(lp, "css only", "no assets"):
		slots.AssetPolicy = "css_only"
	}
	if kind == TaskUIFeatureAddition {
		slots.TargetSurface = inferTargetSurface(lp)
	}
	if kind == TaskGreenfieldFrontendGame {
		slots.Mechanics = inferGameMechanics(lp)
	}
	return slots
}

func frameworkFromPromptOrRepo(lp string, fingerprint RepoFingerprint) string {
	switch {
	case strings.Contains(lp, "next.js"), strings.Contains(lp, "nextjs"), strings.Contains(lp, " next "):
		return "next"
	case strings.Contains(lp, "react"):
		return "react"
	case strings.Contains(lp, "vue"):
		return "vue"
	case strings.Contains(lp, "svelte"):
		return "svelte"
	}
	for _, framework := range fingerprint.Frameworks {
		switch framework {
		case "next", "react", "vue", "svelte":
			return framework
		}
	}
	return ""
}

func runtimeFromPromptOrRepo(lp string, fingerprint RepoFingerprint) string {
	switch {
	case strings.Contains(lp, "vite"):
		return "vite"
	case strings.Contains(lp, "next.js"), strings.Contains(lp, "nextjs"):
		return "next"
	}
	for _, framework := range fingerprint.Frameworks {
		switch framework {
		case "vite", "next":
			return framework
		}
	}
	return ""
}

func inferTheme(lp string) string {
	switch {
	case containsAny(lp, "synthwave", "neonwave"):
		return "synthwave"
	case containsAny(lp, "forest", "tree", "trees", "woodland", "nature"):
		return "forest"
	case containsAny(lp, "space", "galaxy", "cosmic"):
		return "space"
	case containsAny(lp, "ocean", "sea", "underwater"):
		return "ocean"
	}
	return ""
}

func inferTargetSurface(lp string) string {
	for _, candidate := range []string{"sidebar", "navbar", "hero", "landing page", "dashboard", "settings page", "profile page", "form"} {
		if containsPhrase(lp, candidate) {
			return candidate
		}
	}
	return ""
}

func inferGameMechanics(lp string) []string {
	mechanics := make([]string, 0, 5)
	add := func(name string) {
		for _, item := range mechanics {
			if item == name {
				return
			}
		}
		mechanics = append(mechanics, name)
	}
	if containsAny(lp, "idle clicker", "clicker", "incremental") {
		add("manual_click")
		add("passive_income")
		add("upgrades")
	}
	if containsAny(lp, "prestige", "rebirth") {
		add("prestige")
	}
	if containsAny(lp, "save", "persist", "local storage") {
		add("persistence")
	}
	return mechanics
}

func generateQuestions(prompt string, kind TaskKind, slots Slots, fingerprint RepoFingerprint) []ClarificationQuestion {
	if prefersDefaults(prompt) {
		return nil
	}
	if kind == TaskGreenfieldFrontendApp && isBlueprintPhasePrompt(strings.ToLower(strings.TrimSpace(prompt))) && fingerprint.BlueprintDocs {
		return nil
	}
	questions := make([]ClarificationQuestion, 0, 3)
	switch kind {
	case TaskGreenfieldFrontendGame, TaskGreenfieldFrontendApp:
		if slots.ProjectMode == "" && !fingerprint.ExistingRepo {
			questions = append(questions, ClarificationQuestion{
				ID:            "project_mode",
				Question:      "Should this be a new standalone app or a feature inside an existing repo?",
				Why:           "This changes the bootstrap steps and file ownership.",
				DefaultAnswer: "new standalone app",
				Options:       []string{"new standalone app", "inside an existing repo"},
			})
		}
		if slots.DeviceTarget == "" {
			questions = append(questions, ClarificationQuestion{
				ID:            "device_target",
				Question:      "Should I target desktop, mobile, or a responsive web layout for both?",
				Why:           "It changes layout, interaction sizing, and acceptance criteria.",
				DefaultAnswer: "responsive web layout for both",
				Options:       []string{"desktop", "mobile", "responsive web for both"},
			})
		}
		if kind == TaskGreenfieldFrontendGame && slots.Persistence == "" {
			questions = append(questions, ClarificationQuestion{
				ID:            "persistence",
				Question:      "Should progress persist between sessions?",
				Why:           "It determines whether the initial plan includes save/load state.",
				DefaultAnswer: "yes, persist in localStorage",
				Options:       []string{"yes, localStorage", "no persistence"},
			})
		}
	}
	if len(questions) > 3 {
		questions = questions[:3]
	}
	return questions
}

func applyDefaults(prompt string, kind TaskKind, slots Slots, fingerprint RepoFingerprint) ([]AppliedDefault, []string, Slots) {
	out := slots
	defaults := make([]AppliedDefault, 0, 8)
	assumptions := make([]string, 0, 8)
	add := func(slot, value, reason string) {
		defaults = append(defaults, AppliedDefault{Slot: slot, Value: value, Reason: reason})
		assumptions = append(assumptions, fmt.Sprintf("If the user does not override `%s`, assume `%s`.", slot, value))
	}

	if out.ProjectMode == "" {
		if fingerprint.ExistingRepo {
			if repoLooksLikeScaffold(fingerprint) && (kind == TaskGreenfieldFrontendApp || kind == TaskGreenfieldFrontendGame) {
				out.ProjectMode = "repo_scaffold"
				add("project_mode", out.ProjectMode, "the repo exists but looks like a scaffold/blueprint workspace rather than an implemented app")
			} else {
				out.ProjectMode = "existing_repo"
				add("project_mode", out.ProjectMode, "repo evidence already exists in the working directory")
			}
		} else {
			out.ProjectMode = "new_app"
			add("project_mode", out.ProjectMode, "greenfield requests need an explicit bootstrap assumption")
		}
	}
	if out.Framework == "" && (kind == TaskGreenfieldFrontendGame || kind == TaskGreenfieldFrontendApp || kind == TaskUIFeatureAddition) {
		out.Framework = "react"
		add("framework", out.Framework, "frontend experiments here are React-first and React is the safest initial assumption")
	}
	if out.Runtime == "" && out.Framework == "react" {
		if fingerprint.ExistingRepo && containsString(fingerprint.Frameworks, "next") {
			out.Runtime = "next"
			add("runtime", out.Runtime, "existing repo already appears to be a Next app")
		} else {
			out.Runtime = "vite"
			add("runtime", out.Runtime, "standalone React work is cheapest to bootstrap with Vite")
		}
	}
	if out.DeviceTarget == "" && (kind == TaskGreenfieldFrontendGame || kind == TaskGreenfieldFrontendApp) {
		out.DeviceTarget = "responsive_web"
		add("device_target", out.DeviceTarget, "responsive defaults reduce rework when the user did not specify device constraints")
	}
	if out.Persistence == "" && kind == TaskGreenfieldFrontendGame {
		out.Persistence = "local_storage"
		add("persistence", out.Persistence, "idle/incremental games usually feel broken if progress disappears immediately")
	}
	if out.Scope == "" && (kind == TaskGreenfieldFrontendGame || kind == TaskGreenfieldFrontendApp) {
		out.Scope = "simple_demo"
		add("scope", out.Scope, "small initial slices are easier to verify and expand")
	}
	if out.AssetPolicy == "" && (kind == TaskGreenfieldFrontendGame || kind == TaskGreenfieldFrontendApp) {
		out.AssetPolicy = "css_svg_only"
		add("asset_policy", out.AssetPolicy, "avoid network-dependent assets in the first iteration")
	}
	if out.Theme == "" && kind == TaskGreenfieldFrontendGame {
		out.Theme = "neutral"
		add("theme", out.Theme, "game theme was not fully specified")
	}
	if len(out.Mechanics) == 0 && kind == TaskGreenfieldFrontendGame {
		out.Mechanics = []string{"manual_click", "passive_income", "upgrades"}
		add("mechanics", strings.Join(out.Mechanics, ","), "idle clickers need a minimal core loop before styling matters")
	}
	if prefersDefaults(prompt) {
		assumptions = append(assumptions, "User explicitly allowed defaults, so the plan should proceed without another clarification round.")
	}
	return defaults, assumptions, out
}

func prefersDefaults(prompt string) bool {
	lp := strings.ToLower(strings.TrimSpace(prompt))
	return containsAny(lp, "use defaults", "you decide", "decide for me", "no preference", "pick sensible defaults")
}

func containsAny(s string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

func containsPhrase(s, phrase string) bool {
	if strings.TrimSpace(phrase) == "" {
		return false
	}
	pattern := `(^|[^a-z0-9])` + regexp.QuoteMeta(strings.ToLower(strings.TrimSpace(phrase))) + `([^a-z0-9]|$)`
	return regexp.MustCompile(pattern).FindStringIndex(strings.ToLower(s)) != nil
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func isBlueprintPhasePrompt(lp string) bool {
	return (containsAny(lp, "phase 0", "phase zero", "phase 1", "phase one") &&
		containsAny(lp, "todo.md", "todo", "readme.md", "readme")) ||
		(containsAny(lp, "perform phase", "implement phase") && containsAny(lp, "todo", "readme")) ||
		containsAny(lp,
			"continue phase 0",
			"continue phase 1",
			"phase 0 step",
			"phase 1 step",
			"phase0-step",
			"phase1-step",
		)
}
