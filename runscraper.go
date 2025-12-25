package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type ScraperRunner struct {
	ProjectRoot string // absolute path to real project root
}

func NewScraperRunner() *ScraperRunner {
	root, err := findProjectRoot()
	if err != nil {
		log.Fatalf("FATAL: Cannot find project root: %v", err)
	}
	absRoot, _ := filepath.Abs(root)
	log.Printf("Project root resolved to: %s", absRoot)
	return &ScraperRunner{ProjectRoot: absRoot}
}

// ensureContactScraperPy clones the Python scraper if the folder doesn't exist
func EnsureContactScraperPy(projectRoot string) error {
	scraperDir := filepath.Join(projectRoot, "contactscraper-py")

	if _, err := os.Stat(scraperDir); err == nil {
		log.Printf("contactscraper-py already exists at: %s", scraperDir)
		return nil
	}

	log.Println("contactscraper-py not found → cloning from GitHub...")

	cloneCmd := exec.Command("git", "clone", "https://github.com/vrittech/ContactScraper.git", scraperDir)

	cloneCmd.Stdout = os.Stdout
	cloneCmd.Stderr = os.Stderr

	if err := cloneCmd.Run(); err != nil {
		return fmt.Errorf("failed to git clone ContactScraper: %w", err)
	}

	log.Println("Successfully cloned contactscraper-py")
	return nil
}

// findProjectRoot — works reliably with `go run`, `go test`, and compiled binaries
func findProjectRoot() (string, error) {
	// 1. Start from current working directory (this is the correct one when using `go run .`)
	if cwd, err := os.Getwd(); err == nil {
		if isProjectRoot(cwd) {
			return cwd, nil
		}
		// Walk upwards until we find the marker
		dir := cwd
		for dir != "/" && dir != "" {
			if isProjectRoot(dir) {
				return dir, nil
			}
			dir = filepath.Dir(dir)
		}
	}

	// 2. Fallback: try executable directory (only works for compiled binaries)
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		if isProjectRoot(dir) {
			return dir, nil
		}
		// Also walk up from exe dir in case binary is moved
		for dir != "/" && dir != "" {
			if isProjectRoot(dir) {
				return dir, nil
			}
			dir = filepath.Dir(dir)
		}
	}

	return "", fmt.Errorf("could not locate project root (missing contactscraper-py or go.mod)")
}

func isProjectRoot(dir string) bool {
	// We consider a directory the project root if it contains the contactscraper-py folder
	if fi, err := os.Stat(filepath.Join(dir, "contactscraper-py")); err == nil && fi.IsDir() {
		return true
	}
	// Or if it has go.mod (extra safety)
	if fi, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && !fi.IsDir() {
		return true
	}
	return false
}

// RunScraper — the actual logic
func (r *ScraperRunner) RunScraper(args ...string) error {
	pythonDir := filepath.Join(r.ProjectRoot, "contactscraper-py")

	if _, err := os.Stat(pythonDir); err != nil {
		return fmt.Errorf("contactscraper-py directory not found at %s", pythonDir)
	}

	log.Printf("Running scraper in: %s", pythonDir)

	if err := ensureUvInstalled(); err != nil {
		return fmt.Errorf("uv setup failed: %w", err)
	}

	if err := runUv(pythonDir, "sync"); err != nil {
		return fmt.Errorf("uv sync failed: %w", err)
	}

	scraperArgs := append([]string{"run", "scraper_v3.py"}, args...)
	if err := runUv(pythonDir, scraperArgs...); err != nil {
		return fmt.Errorf("scraper execution failed: %w", err)
	}

	return nil
}

func ensureUvInstalled() error {
	if _, err := exec.LookPath("uv"); err == nil {
		return nil
	}

	log.Println("uv not found — installing via official script...")

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("powershell", "-ExecutionPolicy", "Bypass", "-Command",
			"irm https://astral.sh/uv/install.ps1 | iex")
	} else {
		cmd = exec.Command("sh", "-c", "curl -LsSf https://astral.sh/uv/install.sh | sh")
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	// Add ~/.local/bin to current process PATH
	binDir := filepath.Join(os.Getenv("HOME"), ".local", "bin")
	if runtime.GOOS == "windows" {
		binDir = filepath.Join(os.Getenv("USERPROFILE"), ".local", "bin")
	}
	path := os.Getenv("PATH")
	if !strings.Contains(path, binDir) {
		os.Setenv("PATH", binDir+string(filepath.ListSeparator)+path)
	}

	log.Println("uv installed and PATH updated")
	return nil
}

func runUv(dir string, args ...string) error {
	cmd := exec.Command("uv", args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	log.Printf("→ uv %s", strings.Join(args, " "))
	return cmd.Run()
}
