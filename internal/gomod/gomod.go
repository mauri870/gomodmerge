package gomod

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Tidy runs go mod tidy in the given directory. Untracked Go files are hidden
// from it, so that their imports do not add dependencies.
func Tidy(dir string) error {
	args := []string{"mod", "tidy"}
	if files := untrackedGoFiles(dir); len(files) > 0 {
		overlay, err := writeOverlay(files)
		if err != nil {
			return fmt.Errorf("failed to write overlay: %v", err)
		}
		defer os.Remove(overlay)
		args = append(args, "-overlay="+overlay)
	}

	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to run go mod tidy: %v:\n%s", err, out)
	}
	return nil
}

// untrackedGoFiles returns the paths of the Go files under dir that git neither
// tracks nor ignores. Ignored files are left out because they are often
// generated code that the module depends on. It returns nil if git cannot list
// the files, as is the case outside a repository.
func untrackedGoFiles(dir string) []string {
	cmd := exec.Command("git", "ls-files", "-z", "--others", "--exclude-standard", "--", "*.go")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	var files []string
	for name := range bytes.SplitSeq(out, []byte{0}) {
		if len(name) > 0 {
			files = append(files, filepath.Join(dir, string(name)))
		}
	}
	return files
}

// writeOverlay writes a go command -overlay file that hides files, and returns
// its path.
func writeOverlay(files []string) (string, error) {
	// An empty replacement path means the file is treated as deleted.
	replace := make(map[string]string, len(files))
	for _, file := range files {
		replace[file] = ""
	}

	f, err := os.CreateTemp("", "gomodmerge-overlay-*.json")
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := json.NewEncoder(f).Encode(map[string]any{"Replace": replace}); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
