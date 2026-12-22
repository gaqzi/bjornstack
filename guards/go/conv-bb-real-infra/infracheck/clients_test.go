package infracheck_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck"
)

func TestIsClient(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "a client's module path is a client", path: "github.com/lib/pq", want: true},
		{name: "a package below a client, past its major version, is a client", path: "github.com/jackc/pgx/v5/pgxpool", want: true},
		{name: "a path that only starts like a client is not", path: "github.com/lib/pqx", want: false},
		{name: "a path above a client is not", path: "github.com/lib", want: false},
		{name: "a cloud storage client is not infrastructure a test has to start", path: "github.com/aws/aws-sdk-go-v2/service/s3", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := infracheck.IsClient(tc.path)

			require.Equal(t, tc.want, got, "expected whether %s is a client", tc.path)
		})
	}
}
