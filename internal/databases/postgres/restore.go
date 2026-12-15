package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

func Restore(ctx context.Context, executable string, args []string, r io.Reader) error {
	cmdPath, err := exec.LookPath(executable)
	if err != nil {
		return fmt.Errorf("'%s' not found in $PATH:"+
			"install PostgreSQL client tools or add their bin directory to PATH", executable)
	}

	cmd := exec.CommandContext(ctx, cmdPath, args...)
	cmd.Stdin = r
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("restoration interrupted: %w", errors.Join(err, ctx.Err()))
		}
		return fmt.Errorf("restoration failed: %w", err)
	}

	return nil
}
