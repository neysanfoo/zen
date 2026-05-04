package python

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// Version represents a discovered Python installation.
type Version struct {
	Path    string
	Version string
}

// FindVersions scans the system for all available Python 3 installations.
func FindVersions() []Version {
	seen := make(map[string]bool)
	var versions []Version

	names := []string{
		"python3.14", "python3.13", "python3.12", "python3.11", "python3.10",
		"python3.9", "python3.8", "python3",
	}

	searchPaths := extraSearchPaths()

	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil {
			addVersion(&versions, seen, path)
		}
		for _, dir := range searchPaths {
			path := filepath.Join(dir, name)
			if _, err := os.Stat(path); err == nil {
				addVersion(&versions, seen, path)
			}
		}
	}

	sort.Slice(versions, func(i, j int) bool {
		return versions[i].Version > versions[j].Version
	})
	return versions
}

func addVersion(versions *[]Version, seen map[string]bool, path string) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		resolved = path
	}
	if seen[resolved] {
		return
	}
	seen[resolved] = true
	if ver := GetVersion(path); ver != "" {
		*versions = append(*versions, Version{Path: path, Version: ver})
	}
}

func extraSearchPaths() []string {
	var paths []string

	if runtime.GOOS == "darwin" {
		paths = append(paths, "/opt/homebrew/bin", "/usr/local/bin")
		for v := 8; v <= 15; v++ {
			paths = append(paths,
				fmt.Sprintf("/opt/homebrew/opt/python@3.%d/bin", v),
				fmt.Sprintf("/usr/local/opt/python@3.%d/bin", v),
			)
		}
	} else {
		paths = append(paths, "/usr/local/bin", "/usr/bin")
	}

	// pyenv installations
	if home, err := os.UserHomeDir(); err == nil {
		pyenvRoot := filepath.Join(home, ".pyenv", "versions")
		if entries, err := os.ReadDir(pyenvRoot); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					paths = append(paths, filepath.Join(pyenvRoot, e.Name(), "bin"))
				}
			}
		}
	}

	return paths
}

// GetVersion runs `python --version` and returns the version string (e.g. "3.11.5").
func GetVersion(pythonPath string) string {
	out, err := exec.Command(pythonPath, "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(string(out)), "Python ")
}

// Resolve takes a Python specifier and returns an absolute path to the binary.
// Accepted formats: "3.11", "3.11.5", "python3.11", "/usr/bin/python3"
func Resolve(requested string) (string, error) {
	// Absolute path
	if filepath.IsAbs(requested) {
		if _, err := os.Stat(requested); err == nil {
			return requested, nil
		}
		return "", fmt.Errorf("python not found at %s", requested)
	}

	// Version number like "3.11" or "3.11.5"
	if len(requested) > 0 && requested[0] >= '0' && requested[0] <= '9' {
		// Try pythonX.Y in PATH
		name := "python" + requested
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
		// Search all discovered versions
		for _, v := range FindVersions() {
			if strings.HasPrefix(v.Version, requested) {
				return v.Path, nil
			}
		}
		return "", fmt.Errorf("python %s not found (searched PATH and common locations)", requested)
	}

	// Binary name like "python3" or "python3.11"
	if path, err := exec.LookPath(requested); err == nil {
		return path, nil
	}
	return "", fmt.Errorf("python '%s' not found in PATH", requested)
}
