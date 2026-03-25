package planner

import (
	"encoding/json"
	"fmt"
	"strings"
)

func (p Plan) HasClarifyingQuestions() bool {
	return len(p.Questions) > 0
}

func (p Plan) ClarificationPrompt() string {
	if len(p.Questions) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Before I start implementation, answer these high-impact planning questions.\n")
	b.WriteString("Reply with short answers, or say `use defaults` and I will proceed.\n\n")
	for i, q := range p.Questions {
		fmt.Fprintf(&b, "%d. %s\n", i+1, q.Question)
		if len(q.Options) > 0 {
			b.WriteString("   Options: " + strings.Join(q.Options, ", ") + "\n")
		}
		if strings.TrimSpace(q.DefaultAnswer) != "" {
			b.WriteString("   Default if unanswered: " + q.DefaultAnswer + "\n")
		}
		if strings.TrimSpace(q.Why) != "" {
			b.WriteString("   Why it matters: " + q.Why + "\n")
		}
	}
	return strings.TrimSpace(b.String())
}

func (p Plan) Markdown() string {
	var b strings.Builder
	b.WriteString("# Delta Plan\n\n")
	b.WriteString("## Summary\n")
	b.WriteString("- Task kind: `" + string(p.TaskKind) + "`\n")
	b.WriteString("- " + p.Summary + "\n")
	if p.Fingerprint.ExistingRepo {
		b.WriteString("- Existing repo detected: yes\n")
	} else {
		b.WriteString("- Existing repo detected: no\n")
	}
	if len(p.Fingerprint.Frameworks) > 0 {
		b.WriteString("- Frameworks: `" + strings.Join(p.Fingerprint.Frameworks, ", ") + "`\n")
	}
	if len(p.Fingerprint.Languages) > 0 {
		b.WriteString("- Languages: `" + strings.Join(p.Fingerprint.Languages, ", ") + "`\n")
	}
	b.WriteString("\n## Slots\n")
	writeSlot(&b, "framework", p.Slots.Framework)
	writeSlot(&b, "runtime", p.Slots.Runtime)
	writeSlot(&b, "project_mode", p.Slots.ProjectMode)
	writeSlot(&b, "device_target", p.Slots.DeviceTarget)
	writeSlot(&b, "persistence", p.Slots.Persistence)
	writeSlot(&b, "scope", p.Slots.Scope)
	writeSlot(&b, "asset_policy", p.Slots.AssetPolicy)
	writeSlot(&b, "theme", p.Slots.Theme)
	writeSlot(&b, "target_surface", p.Slots.TargetSurface)
	if len(p.Slots.Mechanics) > 0 {
		b.WriteString("- mechanics: `" + strings.Join(p.Slots.Mechanics, ", ") + "`\n")
	}
	if len(p.Questions) > 0 {
		b.WriteString("\n## Clarifying Questions\n")
		for i, q := range p.Questions {
			fmt.Fprintf(&b, "%d. %s\n", i+1, q.Question)
			if strings.TrimSpace(q.DefaultAnswer) != "" {
				b.WriteString("   Default: " + q.DefaultAnswer + "\n")
			}
		}
	}
	if len(p.Defaults) > 0 {
		b.WriteString("\n## Defaults\n")
		for _, item := range p.Defaults {
			b.WriteString("- `" + item.Slot + "` -> `" + item.Value + "`: " + item.Reason + "\n")
		}
	}
	if len(p.Assumptions) > 0 {
		b.WriteString("\n## Assumptions\n")
		for _, item := range p.Assumptions {
			b.WriteString("- " + item + "\n")
		}
	}
	if len(p.WorkOrders) > 0 {
		b.WriteString("\n## Work Orders\n")
		for i, item := range p.WorkOrders {
			fmt.Fprintf(&b, "%d. `%s` - %s\n", i+1, item.ID, item.Summary)
			if strings.TrimSpace(item.Why) != "" {
				b.WriteString("   Why: " + item.Why + "\n")
			}
			if len(item.AllowedPaths) > 0 {
				b.WriteString("   Allowed paths: `" + strings.Join(item.AllowedPaths, ", ") + "`\n")
			}
			if len(item.Acceptance) > 0 {
				b.WriteString("   Acceptance: " + strings.Join(item.Acceptance, "; ") + "\n")
			}
		}
	}
	return strings.TrimSpace(b.String())
}

func (p Plan) SystemContext() string {
	raw, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return "Delta planner context unavailable."
	}
	return "Delta planner IR. Prefer this structured plan over ad-hoc decomposition.\n" +
		"If the user later answers clarification questions or says `use defaults`, regenerate the plan from the updated conversation.\n\n" +
		string(raw)
}

func (p Plan) ExecutionBrief() string {
	var b strings.Builder
	b.WriteString("Delta execution brief:\n")
	b.WriteString("- task kind: `" + string(p.TaskKind) + "`\n")
	if strings.TrimSpace(p.Summary) != "" {
		b.WriteString("- summary: " + p.Summary + "\n")
	}
	if strings.TrimSpace(p.Slots.ProjectMode) != "" {
		b.WriteString("- project mode: `" + p.Slots.ProjectMode + "`\n")
	}
	if strings.TrimSpace(p.Slots.Scope) != "" {
		b.WriteString("- scope: `" + p.Slots.Scope + "`\n")
	}
	if len(p.WorkOrders) > 0 {
		b.WriteString("- ordered work:\n")
		for i, item := range p.WorkOrders {
			fmt.Fprintf(&b, "  %d. %s\n", i+1, item.Summary)
			if len(item.Acceptance) > 0 {
				b.WriteString("     acceptance: " + strings.Join(item.Acceptance, "; ") + "\n")
			}
			if len(item.AllowedPaths) > 0 {
				b.WriteString("     allowed paths: " + strings.Join(item.AllowedPaths, ", ") + "\n")
			}
		}
	}
	return strings.TrimSpace(b.String())
}

func writeSlot(b *strings.Builder, name, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		b.WriteString("- " + name + ": `(unset)`\n")
		return
	}
	b.WriteString("- " + name + ": `" + value + "`\n")
}

func summarize(kind TaskKind, slots Slots, fingerprint RepoFingerprint) string {
	switch kind {
	case TaskGreenfieldFrontendGame:
		return "Greenfield frontend game request. Use template-guided planning, ask only high-impact questions, then expand into bounded work orders."
	case TaskGreenfieldFrontendApp:
		return "Greenfield frontend app request. Use the task archetype to avoid inventing the plan from scratch."
	case TaskUIFeatureAddition:
		return "UI feature request in an existing or inferred frontend surface. Follow local conventions and keep the implementation scoped."
	case TaskRepoBugfix:
		if fingerprint.ExistingRepo {
			return "Repository bugfix request. Prefer evidence-guided narrowing around failing surfaces instead of broad planning."
		}
		return "Bugfix-style request without clear repo evidence. Keep the plan narrow and verification-first."
	case TaskTestRepair:
		return "Test repair request. Reproduce the failure, patch the owning code or tests minimally, then rerun the targeted check."
	default:
		return "General coding request. Keep work orders concrete, bounded, and verifiable."
	}
}
