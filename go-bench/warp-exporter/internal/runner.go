package internal

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"
)

type RunResult struct {
	Stdout 		string
	Stderr		string
	ExitCode	int
	Duration 	time.Duration
}

func RunWarpPut(ctx context.Context, cfg Config) (RunResult, error) {
	args := []string{
		"put",
		"--host", cfg.Host,
		"--access-key", cfg.AccessKey,
		"--secret-key", cfg.SecretKey,
		"--bucket", cfg.Bucket, 
		"--duration", cfg.Duration.String(),
		"--obj.size", cfg.ObjSize,
		"--concurrent", fmt.Sprintf("%d", cfg.Concurrent),
	}

	if cfg.UseTLS {
		args = append(args, "--tls")
	}

	if cfg.NoClear {
		args = append(args, "--noclear")
	}

	cmd := exec.CommandContext(ctx, cfg.WarpPath, args...)

	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	start := time.Now()
	err := cmd.Run()
	dur := time.Since(start)

	exitCode := 0
	if cmd.ProcessState != nil {
		exitCode = cmd.ProcessState.ExitCode()
	}

	res := RunResult{
		Stdout:		outBuf.String(),
		Stderr:		errBuf.String(),
		ExitCode:	exitCode,
		Duration:	dur,
	}

	if err != nil {
		return res, err
	}

	return res, nil
}
