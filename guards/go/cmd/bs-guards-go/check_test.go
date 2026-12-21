package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExitStatus_Classification(t *testing.T) {
	tests := []struct {
		name string
		vet  toolResult
		lint toolResult
		want int
	}{
		{
			name: "both tools clean exits 0",
			vet:  toolResult{code: 0, output: ""},
			lint: toolResult{code: 0, output: ""},
			want: 0,
		},
		{
			name: "vet findings exit 1",
			vet:  toolResult{code: 1, output: "./tiny.go:6:12: channel buffer is not 0 or 1"},
			lint: toolResult{code: 0, output: ""},
			want: 1,
		},
		{
			name: "golangci-lint findings exit 1",
			vet:  toolResult{code: 0, output: ""},
			lint: toolResult{code: 1, output: "tiny.go:4:6: exported func Add should have comment (revive)"},
			want: 1,
		},
		{
			name: "findings in both tools exit 1",
			vet:  toolResult{code: 1, output: "./tiny.go:6:12: channel buffer is not 0 or 1"},
			lint: toolResult{code: 1, output: "tiny.go:4:6: exported func Add should have comment (revive)"},
			want: 1,
		},
		{
			name: "vet exit code above 1 exits 2",
			vet:  toolResult{code: 2, output: "go: cannot load packages"},
			lint: toolResult{code: 0, output: ""},
			want: 2,
		},
		{
			name: "vet type-check failure reported as a finding exits 2",
			vet:  toolResult{code: 1, output: "vet: ./tiny.go:3:19: expected ')', found '{'"},
			lint: toolResult{code: 0, output: ""},
			want: 2,
		},
		{
			name: "golangci-lint exit code above 1 exits 2",
			vet:  toolResult{code: 0, output: ""},
			lint: toolResult{code: 3, output: "Error: can't load config"},
			want: 2,
		},
		{
			name: "golangci-lint type-check finding exits 2",
			vet:  toolResult{code: 0, output: ""},
			lint: toolResult{code: 1, output: "tiny.go:3:19: expected ')', found '{' (typecheck)"},
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := exitStatus(tt.vet, tt.lint)

			require.Equal(t, tt.want, got, "expected exitStatus for vet %+v and golangci-lint %+v", tt.vet, tt.lint)
		})
	}
}

func TestEmbeddedConfig_HoldsNoBjornstackExamplePaths(t *testing.T) {
	config := string(embeddedConfig)

	require.NotContains(t, config, "guards/go/depguard/", "expected the embedded config to drop the depguard example paths")
	require.NotContains(t, config, "conv-event-store-writer/good/userview", "expected the embedded config to drop the event-store-writer example path")
	require.Contains(t, config, "black-box-no-production-import:", "expected the embedded config to keep the black-box rule")
}
