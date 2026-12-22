package analyzer

import (
	"go/ast"
	"slices"
	"strconv"
	"strings"

	"github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck"
)

// storageClients holds the import paths, without a /vN major version
// suffix, of the cloud storage clients. README.md lists the same paths.
var storageClients = []string{
	"github.com/aws/aws-sdk-go-v2/service/s3",
	"github.com/aws/aws-sdk-go/service/s3",
	"cloud.google.com/go/storage",
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob",
	"github.com/minio/minio-go",
}

// CallsNetworkService reports whether a package that imports importPath
// calls a network service: net, net/http, gRPC, database/sql, an
// infrastructure client (infracheck.IsClient) or a cloud storage client.
func CallsNetworkService(importPath string) bool {
	switch importPath {
	case "net", "net/http", "database/sql":
		return true
	}
	return isWithin(importPath, "google.golang.org/grpc") ||
		infracheck.IsClient(importPath) ||
		slices.ContainsFunc(storageClients, func(client string) bool { return isWithin(importPath, client) })
}

// isWithin reports whether importPath is root or a package below it.
func isWithin(importPath, root string) bool {
	return importPath == root || strings.HasPrefix(importPath, root+"/")
}

func importsNetworkService(file *ast.File) bool {
	return slices.ContainsFunc(file.Imports, func(imp *ast.ImportSpec) bool {
		path, err := strconv.Unquote(imp.Path.Value)
		return err == nil && CallsNetworkService(path)
	})
}
