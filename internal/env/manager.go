package env

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/neysanfoo/zen/internal/config"
	"github.com/neysanfoo/zen/internal/python"
)

// Info holds metadata about a virtual environment.
type Info struct {
	Name          string
	Path          string
	PythonVersion string
	PackageCount  int
	Size          int64
	Created       time.Time
	Active        bool
}

// Manager provides operations on virtual environments.
type Manager struct {
	Cfg *config.Config
}

func NewManager(cfg *config.Config) *Manager {
	return &Manager{Cfg: cfg}
}

// EnsureDir creates the environments directory if it doesn't exist.
func (m *Manager) EnsureDir() error {
	return os.MkdirAll(m.Cfg.EnvDir, 0o755)
}

// Path returns the full filesystem path for the named environment.
func (m *Manager) Path(name string) string {
	return filepath.Join(m.Cfg.EnvDir, name)
}

// Exists returns true if the named directory exists.
func (m *Manager) Exists(name string) bool {
	fi, err := os.Stat(m.Path(name))
	return err == nil && fi.IsDir()
}

// IsEnv returns true if the named directory is a valid virtualenv.
func (m *Manager) IsEnv(name string) bool {
	_, err := os.Stat(filepath.Join(m.Path(name), "bin", "activate"))
	return err == nil
}

// List returns info for every environment in the env directory.
func (m *Manager) List() ([]Info, error) {
	entries, err := os.ReadDir(m.Cfg.EnvDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	activeEnv := os.Getenv("VIRTUAL_ENV")
	var envs []Info

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		envPath := m.Path(name)

		// Only include valid virtualenvs
		if _, err := os.Stat(filepath.Join(envPath, "bin", "activate")); err != nil {
			continue
		}

		info := Info{
			Name:   name,
			Path:   envPath,
			Active: envPath == activeEnv,
		}
		if ver := python.GetVersion(filepath.Join(envPath, "bin", "python")); ver != "" {
			info.PythonVersion = ver
		}
		if fi, err := e.Info(); err == nil {
			info.Created = fi.ModTime()
		}
		envs = append(envs, info)
	}
	return envs, nil
}

// Create makes a new virtualenv with the given Python interpreter.
// Prefers virtualenv if available, falls back to the stdlib venv module.
func (m *Manager) Create(name, pythonPath string) error {
	envPath := m.Path(name)
	if m.Exists(name) {
		return fmt.Errorf("environment '%s' already exists", name)
	}

	var cmd *exec.Cmd
	if hasModule(pythonPath, "virtualenv") {
		cmd = exec.Command(pythonPath, "-m", "virtualenv", envPath)
	} else {
		cmd = exec.Command(pythonPath, "-m", "venv", envPath)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		// Clean up partial environment on failure
		os.RemoveAll(envPath)
		return err
	}
	return nil
}

// InstallRequirements runs pip install -r inside the named environment.
func (m *Manager) InstallRequirements(name, reqFile string) error {
	pip := filepath.Join(m.Path(name), "bin", "pip")
	cmd := exec.Command(pip, "install", "-r", reqFile)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Run executes a command inside the named environment without activating it.
func (m *Manager) Run(name, command string, cmdArgs []string) error {
	envPath := m.Path(name)
	binDir := filepath.Join(envPath, "bin")

	// Prefer the command from the env's bin directory
	if _, err := os.Stat(filepath.Join(binDir, command)); err == nil {
		command = filepath.Join(binDir, command)
	}

	cmd := exec.Command(command, cmdArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = buildEnv(envPath, binDir)

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		return err
	}
	return nil
}

func buildEnv(envPath, binDir string) []string {
	sysEnv := os.Environ()
	venvSet := false
	for i, e := range sysEnv {
		if strings.HasPrefix(e, "PATH=") {
			sysEnv[i] = "PATH=" + binDir + ":" + e[5:]
		} else if strings.HasPrefix(e, "VIRTUAL_ENV=") {
			sysEnv[i] = "VIRTUAL_ENV=" + envPath
			venvSet = true
		}
	}
	if !venvSet {
		sysEnv = append(sysEnv, "VIRTUAL_ENV="+envPath)
	}
	return sysEnv
}

// Remove deletes the named environment from disk.
func (m *Manager) Remove(name string) error {
	if !m.Exists(name) {
		return fmt.Errorf("environment '%s' does not exist", name)
	}
	return os.RemoveAll(m.Path(name))
}

// GetInfo returns detailed information about a single environment.
func (m *Manager) GetInfo(name string) (*Info, error) {
	if !m.Exists(name) {
		return nil, fmt.Errorf("environment '%s' does not exist", name)
	}

	envPath := m.Path(name)
	info := &Info{
		Name:   name,
		Path:   envPath,
		Active: envPath == os.Getenv("VIRTUAL_ENV"),
	}

	if ver := python.GetVersion(filepath.Join(envPath, "bin", "python")); ver != "" {
		info.PythonVersion = ver
	}
	info.PackageCount = countPackages(envPath)
	info.Size = dirSize(envPath)
	if fi, err := os.Stat(envPath); err == nil {
		info.Created = fi.ModTime()
	}
	return info, nil
}

// Names returns just the names of all environments.
func (m *Manager) Names() []string {
	envs, _ := m.List()
	names := make([]string, len(envs))
	for i, e := range envs {
		names[i] = e.Name
	}
	return names
}

// ActivateCmd returns the shell command to activate the named environment.
func (m *Manager) ActivateCmd(name string) string {
	p := filepath.Join(m.Path(name), "bin", "activate")
	// Escape single quotes for safe shell eval: ' → '\''
	escaped := strings.ReplaceAll(p, "'", "'\\''")
	return fmt.Sprintf("source '%s'", escaped)
}

func hasModule(pythonPath, module string) bool {
	return exec.Command(pythonPath, "-c", "import "+module).Run() == nil
}

func countPackages(envPath string) int {
	libDir := filepath.Join(envPath, "lib")
	entries, err := os.ReadDir(libDir)
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "python") && e.IsDir() {
			sp := filepath.Join(libDir, e.Name(), "site-packages")
			pkgs, err := os.ReadDir(sp)
			if err != nil {
				return 0
			}
			count := 0
			for _, p := range pkgs {
				if strings.HasSuffix(p.Name(), ".dist-info") {
					count++
				}
			}
			return count
		}
	}
	return 0
}

func dirSize(path string) int64 {
	var size int64
	_ = filepath.Walk(path, func(_ string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return nil
		}
		size += fi.Size()
		return nil
	})
	return size
}
