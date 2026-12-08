package vignet

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/bundle"
	"github.com/stretchr/testify/require"

	"github.com/networkteam/vignet/policy"
)

// Only valid in Rego v0: rules without "if" and "contains".
const regoV0OnlyPolicy = `package vignet.request.patch

violations[msg] {
	cmd := input.patchRequest.commands[_]
	not startswith(cmd.path, sprintf("%s/", [input.authCtx.gitLabClaims.project_path]))
	msg := sprintf("path %q not allowed", [cmd.path])
}
`

// Only valid in Rego v1: "if" and "contains" without importing future.keywords.
const regoV1OnlyPolicy = `package vignet.request.patch

violations contains msg if {
	some cmd in input.patchRequest.commands
	not startswith(cmd.path, sprintf("%s/", [input.authCtx.gitLabClaims.project_path]))
	msg := sprintf("path %q not allowed", [cmd.path])
}
`

func TestRegoAuthorizer_RegoVersion(t *testing.T) {
	tests := []struct {
		name        string
		policy      string // empty uses the built-in default policy
		regoVersion ast.RegoVersion
		wantLoadErr bool
	}{
		{name: "v0 policy with v0", policy: regoV0OnlyPolicy, regoVersion: ast.RegoV0},
		{name: "v0 policy with v1", policy: regoV0OnlyPolicy, regoVersion: ast.RegoV1, wantLoadErr: true},
		{name: "v1 policy with v1", policy: regoV1OnlyPolicy, regoVersion: ast.RegoV1},
		{name: "v1 policy with v0", policy: regoV1OnlyPolicy, regoVersion: ast.RegoV0, wantLoadErr: true},
		{name: "default policy with v0", regoVersion: ast.RegoV0},
		{name: "default policy with v1", regoVersion: ast.RegoV1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			withRegoVersion := func(r *bundle.Reader) {
				r.WithRegoVersion(tt.regoVersion)
			}

			var (
				b   *bundle.Bundle
				err error
			)
			if tt.policy == "" {
				b, err = policy.LoadDefaultBundle(withRegoVersion)
			} else {
				dir := t.TempDir()
				require.NoError(t, os.WriteFile(filepath.Join(dir, "policy.rego"), []byte(tt.policy), 0o600))
				b, err = policy.LoadBundle(dir, withRegoVersion)
			}
			if tt.wantLoadErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			authorizer, err := NewRegoAuthorizer(ctx, b, tt.regoVersion)
			require.NoError(t, err)

			authCtx := AuthCtx{GitLabClaims: &GitLabClaims{ProjectPath: "my-group/my-project"}}

			err = authorizer.AllowPatch(ctx, authCtx, "infra", patchRequest{
				Commands: []patchRequestCommand{{Path: "my-group/my-project/release.yaml"}},
			})
			require.NoError(t, err, "own project path must be allowed")

			err = authorizer.AllowPatch(ctx, authCtx, "infra", patchRequest{
				Commands: []patchRequestCommand{{Path: "my-group/other-project/release.yaml"}},
			})
			require.Error(t, err, "other project path must be denied")
		})
	}
}
