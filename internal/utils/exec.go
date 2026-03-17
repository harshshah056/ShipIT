package utils

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// ExecResult holds the result of command execution
type ExecResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Error    error
}

// ExecCommand executes a shell command and returns the result
func ExecCommand(command string, args ...string) *ExecResult {
	logger := GetLogger()
	logger.Debugw("Executing command", "command", command, "args", args)

	cmd := exec.Command(command, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	result := &ExecResult{
		Stdout:   strings.TrimSpace(stdout.String()),
		Stderr:   strings.TrimSpace(stderr.String()),
		ExitCode: exitCode,
		Error:    err,
	}

	if err != nil {
		logger.Debugw("Command failed", "command", command, "exitCode", exitCode, "stderr", result.Stderr)
	}

	return result
}

// ExecCommandInDir executes a command in a specific directory
func ExecCommandInDir(dir, command string, args ...string) *ExecResult {
	logger := GetLogger()
	logger.Debugw("Executing command in directory", "dir", dir, "command", command, "args", args)

	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	result := &ExecResult{
		Stdout:   strings.TrimSpace(stdout.String()),
		Stderr:   strings.TrimSpace(stderr.String()),
		ExitCode: exitCode,
		Error:    err,
	}

	if err != nil {
		logger.Debugw("Command failed", "dir", dir, "command", command, "exitCode", exitCode, "stderr", result.Stderr)
	}

	return result
}

// MustExec executes a command and panics if it fails
func MustExec(command string, args ...string) string {
	result := ExecCommand(command, args...)
	if result.Error != nil {
		panic(fmt.Sprintf("Command failed: %s %v\nError: %v\nStderr: %s", command, args, result.Error, result.Stderr))
	}
	return result.Stdout
}

