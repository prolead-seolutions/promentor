package sandbox

import (
	"context"
	"strings"
	"testing"
)

func TestExecutePythonSnippet(t *testing.T) {
	req := &ExecutionRequest{
		Language: LangPython,
		Code:     "print('Hello from ProMentor Python Sandbox!')",
	}
	res, err := Execute(context.Background(), req)
	if err != nil {
		t.Skipf("Python runtime not installed on host: %v", err)
		return
	}
	if !strings.Contains(res.Stdout, "Hello from ProMentor Python Sandbox!") {
		t.Errorf("expected output to contain greeting, got: %s", res.Stdout)
	}
}

func TestExecuteForbiddenCommand(t *testing.T) {
	req := &ExecutionRequest{
		Language: LangPython,
		Code:     "import os; os.system('rm -rf /')",
	}
	_, err := Execute(context.Background(), req)
	if err != ErrForbiddenCode {
		t.Errorf("expected ErrForbiddenCode, got %v", err)
	}

	// Python open() file access test
	reqPythonOpen := &ExecutionRequest{
		Language: LangPython,
		Code:     "with open('/etc/passwd') as f: print(f.read())",
	}
	if _, err := Execute(context.Background(), reqPythonOpen); err != ErrForbiddenCode {
		t.Errorf("expected ErrForbiddenCode for open(), got %v", err)
	}

	// JavaScript child_process test
	reqJS := &ExecutionRequest{
		Language: LangJavaScript,
		Code:     "const cp = require('child_process'); cp.execSync('id');",
	}
	if _, err := Execute(context.Background(), reqJS); err != ErrForbiddenCode {
		t.Errorf("expected ErrForbiddenCode for JS child_process, got %v", err)
	}

	// Go os/exec test
	reqGo := &ExecutionRequest{
		Language: LangGo,
		Code:     "package main\nimport \"os/exec\"\nfunc main() { exec.Command(\"id\").Run() }",
	}
	if _, err := Execute(context.Background(), reqGo); err != ErrForbiddenCode {
		t.Errorf("expected ErrForbiddenCode for Go os/exec, got %v", err)
	}
}

func TestExecute_BlockedInProductionWithoutDocker(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("SANDBOX_MODE", "")
	t.Setenv("SANDBOX_ALLOW_HOST_EXEC", "")

	_, err := Execute(t.Context(), &ExecutionRequest{
		Language: LangPython,
		Code:     "print(1+1)",
	})
	if err != ErrSandboxIsolatedOnly {
		t.Fatalf("expected ErrSandboxIsolatedOnly in production without docker, got %v", err)
	}
}
