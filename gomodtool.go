package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const gomodtoolDir = ".gomodtool"

var majorVersion = regexp.MustCompile(`^v\d+$`)

type runner struct {
	packageName string
	binaryName  string
	modFile     string
	goVersion   string
}

func newRunnerFromPackage(packageName string) (*runner, error) {
	r := runner{}
	r.packageName = packageName
	r.binaryName = computeBinaryName(packageName)

	if err := r.setup(); err != nil {
		return nil, err
	}

	return &r, nil
}

func newRunnerFromBinaryName(binaryName string) (*runner, error) {
	r := runner{}
	r.binaryName = binaryName

	if err := r.setup(); err != nil {
		return nil, err
	}

	return &r, nil
}

func (r *runner) setup() error {
	r.modFile = filepath.Join(gomodtoolDir, r.binaryName, "go.mod")

	var err error
	r.goVersion, err = currentModuleGoVersion()
	if err != nil {
		return err
	}

	return nil
}

func (r *runner) get() error {
	if err := r.mkdirAll(); err != nil {
		return err
	}
	if !r.modfileExists() {
		if err := r.runCmd("go", "mod", "init", "-modfile", r.modFile, r.binaryName); err != nil {
			return err
		}
	}
	if err := r.runCmd("go", "get", "-modfile", r.modFile, "-tool", r.packageName); err != nil {
		return err
	}
	return nil
}

func (r *runner) tool(args ...string) error {
	args = append(
		[]string{"tool", "-modfile", r.modFile, r.binaryName},
		args...,
	)
	if err := r.runCmd("go", args...); err != nil {
		return err
	}
	return nil
}

func (r *runner) modfileExists() bool {
	_, err := os.Stat(r.modFile)
	return err == nil
}

func (r *runner) runCmd(program string, args ...string) error {
	cmd := exec.CommandContext(context.TODO(), program, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), fmt.Sprintf("GOTOOLCHAIN=go%s", r.goVersion))
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

func (r *runner) mkdirAll() error {
	dir := filepath.Dir(r.modFile)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf(`gomodtool: unable to create "%s" directory: %w`, dir, err)
	}
	return nil
}

// computeBinaryName returns the binary name that `go install <arg>` would produce.
// arg is something like "github.com/go-task/task/v3/cmd/task@latest".
func computeBinaryName(arg string) string {
	p, _, _ := strings.Cut(arg, "@") // drop @version

	name := path.Base(p)
	if majorVersion.MatchString(name) {
		// e.g. "github.com/foo/bar/v2" -> "bar"
		name = path.Base(path.Dir(p))
	}
	return name
}

func currentModuleGoVersion() (string, error) {
	content, err := exec.CommandContext(context.TODO(), "go", "mod", "edit", "-json").Output()
	if err != nil {
		return "", fmt.Errorf("gomodtool: unable to get current module go version")
	}
	var data struct {
		Go string `json:"Go"`
	}
	if err := json.Unmarshal(content, &data); err != nil {
		return "", fmt.Errorf(`gomodtool: unable to parse output of "go mod edit -json": %w`, err)
	}
	return data.Go, nil
}
