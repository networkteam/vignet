package policy

import (
	"embed"
	"fmt"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/bundle"
)

//go:embed *.rego
var DefaultPolicies embed.FS

func LoadDefaultBundle() (*bundle.Bundle, error) {
	fsLoader, err := bundle.NewFSLoader(DefaultPolicies)
	if err != nil {
		return nil, fmt.Errorf("creating loader: %w", err)
	}
	reader := bundle.NewCustomReader(fsLoader).WithRegoVersion(ast.RegoV0)

	b, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading bundle: %w", err)
	}

	return &b, nil
}

func LoadBundle(path string) (*bundle.Bundle, error) {
	dirLoader := bundle.NewDirectoryLoader(path)
	reader := bundle.NewCustomReader(dirLoader).WithRegoVersion(ast.RegoV0)

	b, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading bundle: %w", err)
	}

	return &b, nil
}
