// Package sandbox provides isolated, time-limited code snippet execution for live technical mentoring sessions.
package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// SupportedLanguage defines execution runtimes.
type SupportedLanguage string

const (
	LangGo         SupportedLanguage = "go"
	LangPython     SupportedLanguage = "python"
	LangJavaScript SupportedLanguage = "javascript"
	LangSQL        SupportedLanguage = "sql"
)

var (
	ErrUnsupportedLanguage = errors.New("unsupported programming language")
	ErrExecutionTimeout    = errors.New("code execution timed out (maximum 5 seconds)")
	ErrForbiddenCode       = errors.New("code contains restricted system instructions")
	ErrCodeTooLarge        = errors.New("code snippet exceeds maximum allowed size of 64KB")
	ErrSandboxIsolatedOnly = errors.New("host code execution is disabled in production; configure SANDBOX_MODE=docker")
)

const MaxCodeSnippetBytes = 64 * 1024

var dangerousPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(rm\s+-rf|mkfs|:(){ :\|:& };:|dd\s+if=)`),
	regexp.MustCompile(`(?i)(shutdown|reboot|init\s+0|killall|pkill)`),
	regexp.MustCompile(`(?i)(/dev/|/proc/|/sys/|/etc/shadow|/etc/passwd)`),
	regexp.MustCompile(`(?i)(curl\s+|wget\s+|nc\s+|netcat\s+|/dev/tcp/)`),
}

var languageRestrictions = map[string][]*regexp.Regexp{
	"python": {
		regexp.MustCompile(`(?i)\b(import\s+os|import\s+sys|import\s+subprocess|import\s+socket|import\s+shutil|import\s+pty|import\s+ctypes|import\s+posix|import\s+importlib|import\s+urllib|import\s+requests|import\s+http|from\s+os\s+import|from\s+subprocess\s+import|from\s+socket\s+import|from\s+sys\s+import|from\s+importlib\s+import)\b`),
		regexp.MustCompile(`(?i)\b(__import__|__subclasses__|__bases__|__mro__|__globals__|__builtins__|open\s*\(|eval\s*\(|exec\s*\(|compile\s*\(|getattr\s*\(|globals\s*\(|locals\s*\(|builtins)\b`),
	},
	"javascript": {
		regexp.MustCompile(`(?i)\b(child_process|fs|net|http|https|tls|dgram|cluster|worker_threads|vm)\b`),
		regexp.MustCompile(`(?i)\b(process\.env|process\.exit|process\.binding|process\.mainModule|require\s*\(|import\s*\(|eval\s*\(|new\s+Function|constructor\s*\[\s*['"]constructor['"]\s*\])\b`),
	},
	"go": {
		regexp.MustCompile(`"(os|os/exec|net|net/http|syscall|unsafe|plugin|io/fs|runtime)"`),
	},
}

// ExecutionRequest specifies snippet and environment limits.
type ExecutionRequest struct {
	Language       SupportedLanguage `json:"language"`
	Code           string            `json:"code"`
	Input          string            `json:"input,omitempty"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty"` // Default 5s, max 10s
}

// ExecutionResult holds stdout/stderr and performance metrics.
type ExecutionResult struct {
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	ExitCode        int    `json:"exit_code"`
	ExecutionTimeMs int64  `json:"execution_time_ms"`
	IsError         bool   `json:"is_error"`
	ErrorMessage    string `json:"error_message,omitempty"`
}

type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if l.buf.Len() >= l.max {
		return len(p), nil
	}
	remaining := l.max - l.buf.Len()
	if len(p) > remaining {
		_, _ = l.buf.Write(p[:remaining])
		return len(p), nil
	}
	return l.buf.Write(p)
}

func (l *limitedBuffer) String() string {
	return l.buf.String()
}

// Execute runs the code snippet in a sandboxed ephemeral temp directory with strict resource limits.
func Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error) {
	if req.Code == "" {
		return &ExecutionResult{Stdout: "", ExitCode: 0}, nil
	}

	if len(req.Code) > MaxCodeSnippetBytes {
		return nil, ErrCodeTooLarge
	}

	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	sandboxMode := strings.ToLower(strings.TrimSpace(os.Getenv("SANDBOX_MODE")))
	if (appEnv == "production" || appEnv == "prod" || appEnv == "staging") && sandboxMode != "docker" && os.Getenv("SANDBOX_ALLOW_HOST_EXEC") != "true" {
		return nil, ErrSandboxIsolatedOnly
	}

	// 1. Safety heuristics check
	for _, pattern := range dangerousPatterns {
		if pattern.MatchString(req.Code) {
			return nil, ErrForbiddenCode
		}
	}

	langKey := strings.ToLower(string(req.Language))
	switch langKey {
	case "py":
		langKey = "python"
	case "js", "node":
		langKey = "javascript"
	case "golang":
		langKey = "go"
	case "sqlite":
		langKey = "sql"
	}

	if restrictions, ok := languageRestrictions[langKey]; ok {
		for _, re := range restrictions {
			if re.MatchString(req.Code) {
				return nil, ErrForbiddenCode
			}
		}
	}

	timeout := 5 * time.Second
	if req.TimeoutSeconds > 0 && req.TimeoutSeconds <= 10 {
		timeout = time.Duration(req.TimeoutSeconds) * time.Second
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 2. Create ephemeral temp workspace
	tempDir, err := os.MkdirTemp("", "promentor_sandbox_*")
	if err != nil {
		return nil, fmt.Errorf("failed to create sandbox environment: %w", err)
	}
	defer os.RemoveAll(tempDir)

	startTime := time.Now()
	const maxOutputBytes = 64 * 1024
	stdout := &limitedBuffer{max: maxOutputBytes}
	stderr := &limitedBuffer{max: maxOutputBytes}
	var cmd *exec.Cmd

	switch strings.ToLower(string(req.Language)) {
	case "python", "py":
		scriptPath := filepath.Join(tempDir, "script.py")
		if err := os.WriteFile(scriptPath, []byte(req.Code), 0600); err != nil {
			return nil, err
		}
		if sandboxMode == "docker" {
			cmd = dockerIsolatedCmd(execCtx, tempDir, "python:3.12-alpine", "python3", "/workspace/script.py")
		} else {
			pyBin := "python3"
			if _, err := exec.LookPath("python3"); err != nil {
				pyBin = "python"
			}
			cmd = exec.CommandContext(execCtx, pyBin, "-I", scriptPath)
		}

	case "javascript", "js", "node":
		scriptPath := filepath.Join(tempDir, "script.js")
		if err := os.WriteFile(scriptPath, []byte(req.Code), 0600); err != nil {
			return nil, err
		}
		if sandboxMode == "docker" {
			cmd = dockerIsolatedCmd(execCtx, tempDir, "node:22-alpine", "node", "--max-old-space-size=64", "/workspace/script.js")
		} else {
			cmd = exec.CommandContext(execCtx, "node", "--max-old-space-size=128", scriptPath)
		}

	case "go", "golang":
		mainPath := filepath.Join(tempDir, "main.go")
		code := req.Code
		if !strings.Contains(code, "package ") {
			code = "package main\n\nimport \"fmt\"\n\nfunc main() {\n" + code + "\n}"
		}
		if err := os.WriteFile(mainPath, []byte(code), 0600); err != nil {
			return nil, err
		}
		if sandboxMode == "docker" {
			cmd = dockerIsolatedCmd(execCtx, tempDir, "golang:1.24-alpine", "go", "run", "/workspace/main.go")
		} else {
			cmd = exec.CommandContext(execCtx, "go", "run", mainPath)
		}

	case "sql", "sqlite":
		scriptPath := filepath.Join(tempDir, "query.sql")
		if err := os.WriteFile(scriptPath, []byte(req.Code), 0600); err != nil {
			return nil, err
		}
		if sandboxMode == "docker" {
			cmd = dockerIsolatedCmd(execCtx, tempDir, "keinos/sqlite3:latest", "sqlite3", ":memory:", "-init", "/workspace/query.sql", ".exit")
		} else {
			cmd = exec.CommandContext(execCtx, "sqlite3", ":memory:", "-init", scriptPath, ".exit")
		}

	default:
		return nil, ErrUnsupportedLanguage
	}

	cmd.Dir = tempDir
	cmd.Env = []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"LC_ALL=C.UTF-8",
		"LANG=C.UTF-8",
		"TMPDIR=" + tempDir,
		"HOME=" + tempDir,
	}
	if req.Input != "" {
		cmd.Stdin = strings.NewReader(req.Input)
	}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err = cmd.Run()
	durationMs := time.Since(startTime).Milliseconds()

	// Truncate output to prevent runaway memory usage (64KB max)
	outStr := stdout.String()
	if len(outStr) >= maxOutputBytes {
		outStr = outStr + "\n...[output truncated]"
	}

	errStr := stderr.String()
	if len(errStr) >= maxOutputBytes {
		errStr = errStr + "\n...[error truncated]"
	}

	res := &ExecutionResult{
		Stdout:          outStr,
		Stderr:          errStr,
		ExecutionTimeMs: durationMs,
	}

	if execCtx.Err() == context.DeadlineExceeded {
		res.IsError = true
		res.ErrorMessage = ErrExecutionTimeout.Error()
		res.ExitCode = 124
		return res, nil
	}

	if err != nil {
		res.IsError = true
		res.ErrorMessage = err.Error()
		if exitErr, ok := err.(*exec.ExitError); ok {
			res.ExitCode = exitErr.ExitCode()
		} else {
			res.ExitCode = 1
		}
	}

	return res, nil
}

func dockerIsolatedCmd(ctx context.Context, hostDir, image string, command ...string) *exec.Cmd {
	args := []string{
		"run", "--rm",
		"--network=none",
		"--memory=128m",
		"--cpus=0.5",
		"--pids-limit=32",
		"--read-only",
		"--tmpfs", "/tmp:size=16m,noexec,nosuid",
		"--security-opt=no-new-privileges",
		"--user", "65534:65534",
		"-v", hostDir + ":/workspace:ro",
		image,
	}
	args = append(args, command...)
	return exec.CommandContext(ctx, "docker", args...)
}
