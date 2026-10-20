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
)

var dangerousPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(rm\s+-rf|mkfs|:(){ :\|:& };:|dd\s+if=)`),
	regexp.MustCompile(`(?i)(shutdown|reboot|init\s+0|killall)`),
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

// Execute runs the code snippet in a sandboxed ephemeral temp directory with strict resource limits.
func Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error) {
	if req.Code == "" {
		return &ExecutionResult{Stdout: "", ExitCode: 0}, nil
	}

	// 1. Safety heuristics check
	for _, pattern := range dangerousPatterns {
		if pattern.MatchString(req.Code) {
			return nil, ErrForbiddenCode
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
	var stdout, stderr bytes.Buffer
	var cmd *exec.Cmd

	switch strings.ToLower(string(req.Language)) {
	case "python", "py":
		scriptPath := filepath.Join(tempDir, "script.py")
		if err := os.WriteFile(scriptPath, []byte(req.Code), 0600); err != nil {
			return nil, err
		}
		// Prefer python3 or python
		pyBin := "python3"
		if _, err := exec.LookPath("python3"); err != nil {
			pyBin = "python"
		}
		cmd = exec.CommandContext(execCtx, pyBin, scriptPath)

	case "javascript", "js", "node":
		scriptPath := filepath.Join(tempDir, "script.js")
		if err := os.WriteFile(scriptPath, []byte(req.Code), 0600); err != nil {
			return nil, err
		}
		cmd = exec.CommandContext(execCtx, "node", scriptPath)

	case "go", "golang":
		mainPath := filepath.Join(tempDir, "main.go")
		code := req.Code
		if !strings.Contains(code, "package ") {
			code = "package main\n\nimport \"fmt\"\n\nfunc main() {\n" + code + "\n}"
		}
		if err := os.WriteFile(mainPath, []byte(code), 0600); err != nil {
			return nil, err
		}
		cmd = exec.CommandContext(execCtx, "go", "run", mainPath)

	case "sql", "sqlite":
		scriptPath := filepath.Join(tempDir, "query.sql")
		if err := os.WriteFile(scriptPath, []byte(req.Code), 0600); err != nil {
			return nil, err
		}
		cmd = exec.CommandContext(execCtx, "sqlite3", ":memory:", "-init", scriptPath, ".exit")

	default:
		return nil, ErrUnsupportedLanguage
	}

	cmd.Dir = tempDir
	if req.Input != "" {
		cmd.Stdin = strings.NewReader(req.Input)
	}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	durationMs := time.Since(startTime).Milliseconds()

	// Truncate output to prevent runaway memory usage (64KB max)
	const maxOutputBytes = 64 * 1024
	outStr := stdout.String()
	if len(outStr) > maxOutputBytes {
		outStr = outStr[:maxOutputBytes] + "\n...[output truncated]"
	}

	errStr := stderr.String()
	if len(errStr) > maxOutputBytes {
		errStr = errStr[:maxOutputBytes] + "\n...[error truncated]"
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
