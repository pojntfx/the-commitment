package cmd

import (
	"context"
	"io"

	"github.com/go-git/go-git/v6"
)

type noopSigner struct{}

func newNoopSigner() git.Signer {
	return noopSigner{}
}

func (noopSigner) Sign(_ context.Context, _ io.Reader) ([]byte, error) {
	return nil, nil
}
