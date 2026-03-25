package planner

import "strings"

func expandWorkOrders(kind TaskKind, slots Slots, fingerprint RepoFingerprint) []WorkOrder {
	switch kind {
	case TaskGreenfieldFrontendGame:
		work := []WorkOrder{
			{
				ID:           "app-shell",
				Summary:      "Bootstrap the app shell and route the initial page/frame for the game.",
				Why:          "Every later task needs a stable mounting point and file layout.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"project builds", "the main page renders without runtime errors"},
			},
			{
				ID:           "game-loop",
				Summary:      "Implement the core resource model, click action, and passive income tick.",
				Why:          "The resource loop defines whether the request is actually an idle clicker instead of a static UI.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"manual click increments resources", "passive income updates over time"},
			},
			{
				ID:           "progression",
				Summary:      "Add the upgrade system and progression rules using the selected mechanics.",
				Why:          "Upgrades create the second layer of the idle loop and give the game shape.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"at least one upgrade changes production or click value", "upgrade costs scale predictably"},
			},
			{
				ID:           "theme-ui",
				Summary:      "Apply the requested theme and game HUD styling without introducing asset sprawl.",
				Why:          "Theme work should happen after the game loop exists so styling does not hide broken mechanics.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"UI matches the requested theme", "layout works for the selected device target"},
			},
		}
		if slots.Persistence != "none" {
			work = append(work, WorkOrder{
				ID:           "persistence",
				Summary:      "Persist and restore game state using the selected persistence strategy.",
				Why:          "Persistence is a structural concern and should be explicit instead of retrofitted by accident.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"progress restores after reload", "corrupt storage does not crash the app"},
			})
		}
		work = append(work, verificationWorkOrder(slots.ProjectMode, "frontend"))
		return work
	case TaskGreenfieldFrontendApp:
		if strings.HasPrefix(slots.Scope, "phase_0") {
			return []WorkOrder{
				{
					ID:           "phase-0-baseline",
					Summary:      "Bootstrap the React + TypeScript baseline in the current repo root, including strict config and path aliases.",
					Why:          "Phase 0 is about establishing the project foundation before any themed UI work begins.",
					AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
					Acceptance:   []string{"Vite/React/TypeScript baseline exists", "strict TypeScript and path aliases are configured", "linting/build scripts are defined"},
				},
				{
					ID:           "phase-0-guardrails",
					Summary:      "Add lightweight performance-budget guardrails and document the dependency/runtime constraints from the blueprint docs.",
					Why:          "The README/TODO already defines a performance-first contract, so Phase 0 should codify it early.",
					AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
					Acceptance:   []string{"performance budget or verification script exists", "dependency policy is reflected in docs/config"},
				},
				verificationWorkOrder(slots.ProjectMode, "frontend"),
			}
		}
		if strings.HasPrefix(slots.Scope, "phase_1") {
			return []WorkOrder{
				{
					ID:           "phase-1-theme",
					Summary:      "Implement the token-driven theme layer and global styling utilities described by the blueprint docs.",
					Why:          "Phase 1 starts by establishing the visual system used by the rest of the UI.",
					AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
					Acceptance:   []string{"theme tokens exist", "reduced-motion-safe visual utilities are available", "global styles compile cleanly"},
				},
				{
					ID:           "phase-1-layout",
					Summary:      "Build the responsive layout shell with header, sidebar, footer, and semantic structure.",
					Why:          "The layout shell creates the ownership boundaries for later content and interaction work.",
					AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
					Acceptance:   []string{"layout shell renders", "sidebar/menu interactions are accessible", "semantic landmarks exist"},
				},
				{
					ID:           "phase-1-home-surface",
					Summary:      "Implement the hero, post card, and post grid surfaces as the first vertical slice of the blog UI.",
					Why:          "These components are the concrete Phase 1 feature work after the baseline shell and theme exist.",
					AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
					Acceptance:   []string{"hero component renders", "post cards/grid are responsive", "hover/animation behavior stays lightweight"},
				},
				verificationWorkOrder(slots.ProjectMode, "frontend"),
			}
		}
		return []WorkOrder{
			{
				ID:           "app-shell",
				Summary:      "Create the initial app shell and primary route/screen structure.",
				Why:          "This establishes conventions before feature work begins.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"app builds", "main route renders"},
			},
			{
				ID:           "feature-surface",
				Summary:      "Implement the requested screens or components with minimal but complete state flow.",
				Why:          "Feature work should land as a usable vertical slice rather than a disconnected mockup.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"requested UI is visible", "interactive state works end-to-end"},
			},
			verificationWorkOrder(slots.ProjectMode, "frontend"),
		}
	case TaskUIFeatureAddition:
		return []WorkOrder{
			{
				ID:           "surface-audit",
				Summary:      "Inspect the owning UI surface, related styles, and existing component conventions before editing.",
				Why:          "Context gathering should be deliberate and local, not broad repository wandering.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"target files and existing patterns are identified"},
			},
			{
				ID:           "ui-implementation",
				Summary:      "Implement the requested UI change in the smallest set of files that own the surface.",
				Why:          "Small file sets improve model reliability and deterministic validation.",
				AllowedPaths: allowedFrontendPaths(slots.ProjectMode),
				Acceptance:   []string{"requested UI change is present", "no unrelated surfaces regress"},
			},
			verificationWorkOrder(slots.ProjectMode, "frontend"),
		}
	case TaskRepoBugfix:
		return []WorkOrder{
			{
				ID:           "reproduce",
				Summary:      "Reproduce or inspect the failure first, then narrow ownership to the smallest relevant symbol/file set.",
				Why:          "Bugfix planning should be evidence-guided rather than speculative.",
				AllowedPaths: allowedRepoPaths(fingerprint),
				Acceptance:   []string{"failure surface is identified", "candidate owning files are listed"},
			},
			{
				ID:           "minimal-fix",
				Summary:      "Apply the smallest fix near the owning code and avoid unrelated cleanup.",
				Why:          "Small models degrade quickly when the patch surface expands unnecessarily.",
				AllowedPaths: allowedRepoPaths(fingerprint),
				Acceptance:   []string{"the specific failure is addressed", "diff remains local and explainable"},
			},
			verificationWorkOrder(slots.ProjectMode, "repo"),
		}
	case TaskTestRepair:
		return []WorkOrder{
			{
				ID:           "test-repro",
				Summary:      "Run or inspect the failing test, then map it to the owning implementation and test files.",
				Why:          "Test repair only works if the target failure is concrete.",
				AllowedPaths: allowedRepoPaths(fingerprint),
				Acceptance:   []string{"failing test is identified", "owning code path is localized"},
			},
			{
				ID:           "targeted-repair",
				Summary:      "Patch the implementation or the test with a minimal fix and rerun only the targeted check first.",
				Why:          "Targeted reruns are faster and give better feedback than broad loops.",
				AllowedPaths: allowedRepoPaths(fingerprint),
				Acceptance:   []string{"targeted test passes or clearly advances", "no unrelated files are touched"},
			},
			verificationWorkOrder(slots.ProjectMode, "repo"),
		}
	default:
		return []WorkOrder{
			{
				ID:         "clarify-scope",
				Summary:    "Restate the task in a file-scoped and check-scoped way before editing anything.",
				Why:        "General coding requests need concrete boundaries before delegation.",
				Acceptance: []string{"goal is restated concretely", "next action is verifiable"},
			},
			verificationWorkOrder(slots.ProjectMode, "repo"),
		}
	}
}

func verificationWorkOrder(projectMode, family string) WorkOrder {
	acceptance := []string{"run deterministic checks after edits", "record what passed and what still fails"}
	allowedPaths := allowedFrontendPaths(projectMode)
	if family == "frontend" {
		acceptance = []string{"run build/typecheck after edits", "capture any failing checks for the repair loop"}
	} else {
		allowedPaths = []string{"same files touched by the repair", "relevant tests/build files only"}
	}
	return WorkOrder{
		ID:           "verify",
		Summary:      "Run deterministic validation and stop the loop with explicit pass/fail evidence.",
		Why:          "Validation should be owned by the harness, not left to model discretion.",
		Acceptance:   acceptance,
		AllowedPaths: allowedPaths,
	}
}

func allowedFrontendPaths(projectMode string) []string {
	if projectMode == "existing_repo" {
		return []string{"existing app directories only", "avoid creating a second parallel app"}
	}
	if projectMode == "repo_scaffold" {
		return []string{"repo root app files only", "src/**", "public/**", "package.json", "tsconfig.json", "vite.config.*", "README.md", "TODO.md"}
	}
	return []string{"src/**", "public/**", "package.json", "tsconfig.json", "vite.config.*", "next.config.*"}
}

func allowedRepoPaths(fingerprint RepoFingerprint) []string {
	if !fingerprint.ExistingRepo {
		return []string{"local working directory only"}
	}
	return []string{"smallest owning file set near the failure", "relevant test files", "relevant config/build files only if needed"}
}
