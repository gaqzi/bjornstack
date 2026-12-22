package analyzer_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/analyzer"
)

func TestCallsNetworkService(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "net is a network service", path: "net", want: true},
		{name: "net/http is a network service", path: "net/http", want: true},
		{name: "gRPC is a network service", path: "google.golang.org/grpc", want: true},
		{name: "a package below gRPC is a network service", path: "google.golang.org/grpc/credentials", want: true},
		{name: "database/sql is a network service", path: "database/sql", want: true},
		{name: "an infrastructure client is a network service", path: "github.com/jackc/pgx/v5/pgxpool", want: true},
		{name: "AWS S3 is a network service", path: "github.com/aws/aws-sdk-go-v2/service/s3", want: true},
		{name: "AWS S3 of the v1 SDK is a network service", path: "github.com/aws/aws-sdk-go/service/s3", want: true},
		{name: "Google Cloud Storage is a network service", path: "cloud.google.com/go/storage", want: true},
		{name: "Azure Blob is a network service", path: "github.com/Azure/azure-sdk-for-go/sdk/storage/azblob", want: true},
		{name: "MinIO is a network service", path: "github.com/minio/minio-go/v7", want: true},
		{name: "a path that only starts like a storage client is not", path: "github.com/aws/aws-sdk-go/service/s3x", want: false},
		{name: "a path that only starts like gRPC is not", path: "google.golang.org/grpcx", want: false},
		{name: "os is not", path: "os", want: false},
		{name: "io is not", path: "io", want: false},
		{name: "net/url is not", path: "net/url", want: false},
		{name: "context is not", path: "context", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := analyzer.CallsNetworkService(tc.path)

			require.Equal(t, tc.want, got, "expected whether %s calls a network service", tc.path)
		})
	}
}
