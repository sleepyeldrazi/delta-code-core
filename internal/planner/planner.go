package planner

import "strings"

type TaskKind string

const (
	TaskGeneralCoding          TaskKind = "general_coding"
	TaskRepoBugfix             TaskKind = "repo_bugfix"
	TaskTestRepair             TaskKind = "test_repair"
	TaskUIFeatureAddition      TaskKind = "ui_feature_addition"
	TaskGreenfieldFrontendApp  TaskKind = "greenfield_frontend_app"
	TaskGreenfieldFrontendGame TaskKind = "greenfield_frontend_game"
)

type Request struct {
	Prompt  string
	WorkDir string
}

type RepoFingerprint struct {
	WorkDir        string   `json:"work_dir,omitempty"`
	ExistingRepo   bool     `json:"existing_repo"`
	HasGit         bool     `json:"has_git"`
	HasReadme      bool     `json:"has_readme"`
	HasTodo        bool     `json:"has_todo"`
	BlueprintDocs  bool     `json:"blueprint_docs"`
	HasPackageJSON bool     `json:"has_package_json"`
	HasTSConfig    bool     `json:"has_tsconfig"`
	HasGoMod       bool     `json:"has_go_mod"`
	HasPyProject   bool     `json:"has_pyproject"`
	HasCargoToml   bool     `json:"has_cargo_toml"`
	HasTests       bool     `json:"has_tests"`
	PackageManager string   `json:"package_manager,omitempty"`
	Frameworks     []string `json:"frameworks,omitempty"`
	Languages      []string `json:"languages,omitempty"`
}

type Slots struct {
	Framework     string   `json:"framework,omitempty"`
	Runtime       string   `json:"runtime,omitempty"`
	ProjectMode   string   `json:"project_mode,omitempty"`
	DeviceTarget  string   `json:"device_target,omitempty"`
	Persistence   string   `json:"persistence,omitempty"`
	Scope         string   `json:"scope,omitempty"`
	AssetPolicy   string   `json:"asset_policy,omitempty"`
	Theme         string   `json:"theme,omitempty"`
	TargetSurface string   `json:"target_surface,omitempty"`
	Mechanics     []string `json:"mechanics,omitempty"`
}

type ClarificationQuestion struct {
	ID            string   `json:"id"`
	Question      string   `json:"question"`
	Why           string   `json:"why"`
	DefaultAnswer string   `json:"default_answer"`
	Options       []string `json:"options,omitempty"`
}

type AppliedDefault struct {
	Slot   string `json:"slot"`
	Value  string `json:"value"`
	Reason string `json:"reason"`
}

type WorkOrder struct {
	ID           string   `json:"id"`
	Summary      string   `json:"summary"`
	Why          string   `json:"why,omitempty"`
	AllowedPaths []string `json:"allowed_paths,omitempty"`
	Acceptance   []string `json:"acceptance,omitempty"`
}

type Plan struct {
	Prompt      string                  `json:"prompt"`
	Summary     string                  `json:"summary"`
	TaskKind    TaskKind                `json:"task_kind"`
	Fingerprint RepoFingerprint         `json:"fingerprint"`
	Slots       Slots                   `json:"slots"`
	Questions   []ClarificationQuestion `json:"questions,omitempty"`
	Defaults    []AppliedDefault        `json:"defaults,omitempty"`
	Assumptions []string                `json:"assumptions,omitempty"`
	WorkOrders  []WorkOrder             `json:"work_orders,omitempty"`
}

func Compile(req Request) Plan {
	prompt := strings.TrimSpace(req.Prompt)
	fingerprint := fingerprintRepo(req.WorkDir)
	taskKind := classifyTask(prompt, fingerprint)
	slots := inferSlots(prompt, fingerprint, taskKind)
	questions := generateQuestions(prompt, taskKind, slots, fingerprint)
	defaults, assumptions, normalizedSlots := applyDefaults(prompt, taskKind, slots, fingerprint)
	workOrders := expandWorkOrders(taskKind, normalizedSlots, fingerprint)
	return Plan{
		Prompt:      prompt,
		Summary:     summarize(taskKind, normalizedSlots, fingerprint),
		TaskKind:    taskKind,
		Fingerprint: fingerprint,
		Slots:       normalizedSlots,
		Questions:   questions,
		Defaults:    defaults,
		Assumptions: assumptions,
		WorkOrders:  workOrders,
	}
}
