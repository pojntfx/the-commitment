package cmd

import (
	"bytes"
	"context"
	"io"

	"github.com/ProtonMail/go-crypto/openpgp"
)

type pgpSigner struct {
	entity *openpgp.Entity
}

func (s pgpSigner) Sign(ctx context.Context, message io.Reader) ([]byte, error) {
	var signature bytes.Buffer
	if err := openpgp.ArmoredDetachSign(&signature, s.entity, message, nil); err != nil {
		return nil, err
	}

	return signature.Bytes(), nil
}
