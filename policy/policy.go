package policy

import (
	"embed"
	"fmt"

	"github.com/open-policy-agent/opa/v1/bundle"
)

//go:embed *.rego
var DefaultPolicies embed.FS

// ReaderOption configures the bundle reader before the bundle is read,
// e.g. to set the Rego version with r.WithRegoVersion.
type ReaderOption func(r *bundle.Reader)

func LoadDefaultBundle(opts ...ReaderOption) (*bundle.Bundle, error) {
	fsLoader, err := bundle.NewFSLoader(DefaultPolicies)
	if err != nil {
		return nil, fmt.Errorf("creating loader: %w", err)
	}

	return readBundle(bundle.NewCustomReader(fsLoader), opts)
}

func LoadBundle(path string, opts ...ReaderOption) (*bundle.Bundle, error) {
	dirLoader := bundle.NewDirectoryLoader(path)

	return readBundle(bundle.NewCustomReader(dirLoader), opts)
}

func readBundle(reader *bundle.Reader, opts []ReaderOption) (*bundle.Bundle, error) {
	for _, opt := range opts {
		opt(reader)
	}

	b, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading bundle: %w", err)
	}

	return &b, nil
}
