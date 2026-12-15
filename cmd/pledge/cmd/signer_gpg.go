package cmd

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"

	"github.com/go-git/go-git/v6"
)

type gpgSigner struct {
	key string
}

func newGPGSigner(key string) git.Signer {
	return gpgSigner{key: key}
}

func (s gpgSigner) Sign(ctx context.Context, message io.Reader) ([]byte, error) {
	args := []string{"--detach-sign", "--armor"}
	if s.key != "" {
		args = append(args, "--local-user", s.key)
	}

	cmd := exec.CommandContext(ctx, "gpg", args...)
	cmd.Stdin = message

	output, err := cmd.Output()
	if err != nil {
		var exitError *exec.ExitError
		if errors.As(err, &exitError) {
			return nil, errors.Join(errors.New("could not sign commit with gpg: "+strings.TrimSpace(string(exitError.Stderr))), err)
		}

		return nil, errors.Join(errors.New("could not sign commit with gpg"), err)
	}

	return output, nil
}
