package planner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func repoLooksLikeScaffold(fp RepoFingerprint) bool {
	return fp.ExistingRepo &&
		fp.BlueprintDocs &&
		!fp.HasPackageJSON &&
		!fp.HasTSConfig &&
		!fp.HasGoMod &&
		!fp.HasPyProject &&
		!fp.HasCargoToml
}

func fingerprintRepo(workDir string) RepoFingerprint {
	cwd := strings.TrimSpace(workDir)
	if cwd == "" {
		return RepoFingerprint{}
	}
	if abs, err := filepath.Abs(cwd); err == nil {
		cwd = abs
	}
	fp := RepoFingerprint{
		WorkDir:      cwd,
		ExistingRepo: true,
		HasGit:       fileOrDirExists(filepath.Join(cwd, ".git")),
	}
	fp.HasReadme = fileOrDirExists(filepath.Join(cwd, "README.md"))
	fp.HasTodo = fileOrDirExists(filepath.Join(cwd, "TODO.md"))
	fp.HasPackageJSON = fileOrDirExists(filepath.Join(cwd, "package.json"))
	fp.HasTSConfig = fileOrDirExists(filepath.Join(cwd, "tsconfig.json"))
	fp.HasGoMod = fileOrDirExists(filepath.Join(cwd, "go.mod"))
	fp.HasPyProject = fileOrDirExists(filepath.Join(cwd, "pyproject.toml"))
	fp.HasCargoToml = fileOrDirExists(filepath.Join(cwd, "Cargo.toml"))
	fp.HasTests = hasLikelyTests(cwd)
	if !fp.HasPackageJSON && !fp.HasTSConfig && !fp.HasGoMod && !fp.HasPyProject && !fp.HasCargoToml && !fp.HasGit && !fp.HasReadme && !fp.HasTodo {
		fp.ExistingRepo = false
		return fp
	}
	if fp.HasGoMod {
		fp.Languages = append(fp.Languages, "go")
	}
	if fp.HasPyProject {
		fp.Languages = append(fp.Languages, "python")
	}
	if fp.HasCargoToml {
		fp.Languages = append(fp.Languages, "rust")
	}
	if fp.HasPackageJSON {
		fp.Languages = appendIfMissing(fp.Languages, "javascript")
		if fp.HasTSConfig {
			fp.Languages = appendIfMissing(fp.Languages, "typescript")
		}
		fp.PackageManager = detectPackageManager(cwd)
		pkgJSON, _ := os.ReadFile(filepath.Join(cwd, "package.json"))
		text := strings.ToLower(string(pkgJSON))
		switch {
		case strings.Contains(text, "\"next\""):
			fp.Frameworks = appendIfMissing(fp.Frameworks, "next")
			fp.Frameworks = appendIfMissing(fp.Frameworks, "react")
		case strings.Contains(text, "\"react\""):
			fp.Frameworks = appendIfMissing(fp.Frameworks, "react")
		}
		if strings.Contains(text, "\"vite\"") {
			fp.Frameworks = appendIfMissing(fp.Frameworks, "vite")
		}
		if strings.Contains(text, "\"vue\"") {
			fp.Frameworks = appendIfMissing(fp.Frameworks, "vue")
		}
		if strings.Contains(text, "\"svelte\"") {
			fp.Frameworks = appendIfMissing(fp.Frameworks, "svelte")
		}
	}
	docs := readBlueprintDocs(cwd)
	if docs != "" {
		fp.BlueprintDocs = true
		text := strings.ToLower(docs)
		if strings.Contains(text, "react") {
			fp.Frameworks = appendIfMissing(fp.Frameworks, "react")
		}
		if strings.Contains(text, "vite") {
			fp.Frameworks = appendIfMissing(fp.Frameworks, "vite")
		}
		if strings.Contains(text, "next.js") || strings.Contains(text, "nextjs") || strings.Contains(text, "framework: next") || strings.Contains(text, "\"next\"") {
			fp.Frameworks = appendIfMissing(fp.Frameworks, "next")
		}
		if strings.Contains(text, "typescript") {
			fp.Languages = appendIfMissing(fp.Languages, "typescript")
			fp.Languages = appendIfMissing(fp.Languages, "javascript")
		}
		if fp.PackageManager == "" && strings.Contains(text, "pnpm") {
			fp.PackageManager = "pnpm"
		}
	}
	sort.Strings(fp.Frameworks)
	sort.Strings(fp.Languages)
	return fp
}

func readBlueprintDocs(cwd string) string {
	parts := make([]string, 0, 2)
	for _, name := range []string{"README.md", "TODO.md"} {
		path := filepath.Join(cwd, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := strings.TrimSpace(string(data))
		if text == "" {
			continue
		}
		if len(text) > 12000 {
			text = text[:12000]
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "\n")
}

func appendIfMissing(items []string, value string) []string {
	if value == "" {
		return items
	}
	for _, item := range items {
		if item == value {
			return items
		}
	}
	return append(items, value)
}

func fileOrDirExists(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

func hasLikelyTests(cwd string) bool {
	candidates := []string{
		"tests",
		"test",
		"__tests__",
		"internal",
		"pkg",
		"src",
	}
	for _, candidate := range candidates {
		path := filepath.Join(cwd, candidate)
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return true
		}
	}
	return false
}

func detectPackageManager(cwd string) string {
	switch {
	case fileOrDirExists(filepath.Join(cwd, "pnpm-lock.yaml")):
		return "pnpm"
	case fileOrDirExists(filepath.Join(cwd, "yarn.lock")):
		return "yarn"
	case fileOrDirExists(filepath.Join(cwd, "bun.lockb")) || fileOrDirExists(filepath.Join(cwd, "bun.lock")):
		return "bun"
	case fileOrDirExists(filepath.Join(cwd, "package-lock.json")):
		return "npm"
	default:
		return ""
	}
}
