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
}
