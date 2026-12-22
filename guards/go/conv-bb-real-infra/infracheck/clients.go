package infracheck

import (
	"fmt"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

// clients holds the module paths, without a /vN major version suffix, of
// the clients of infrastructure a black-box test has to start: database
// drivers, Redis clients and queue clients. SQLite drivers and fakes have
// nothing to start and are left out. README.md lists the same paths.
// A //bs:edge package that imports one of these calls a network service,
// so conv-role-directives' testhttp checks its tests (see IsClient).
var clients = map[string]bool{
	// Databases.
	"github.com/jackc/pgx":                          true,
	"github.com/lib/pq":                             true,
	"github.com/go-sql-driver/mysql":                true,
	"github.com/microsoft/go-mssqldb":               true,
	"github.com/denisenkom/go-mssqldb":              true,
	"github.com/sijms/go-ora":                       true,
	"github.com/godror/godror":                      true,
	"go.mongodb.org/mongo-driver":                   true,
	"github.com/ClickHouse/clickhouse-go":           true,
	"github.com/gocql/gocql":                        true,
	"github.com/apache/cassandra-gocql-driver":      true,
	"github.com/neo4j/neo4j-go-driver":              true,
	"github.com/elastic/go-elasticsearch":           true,
	"github.com/couchbase/gocb":                     true,
	"gorm.io/driver/postgres":                       true,
	"gorm.io/driver/mysql":                          true,
	"gorm.io/driver/sqlserver":                      true,
	"gorm.io/driver/clickhouse":                     true,
	"github.com/uptrace/bun/driver/pgdriver":        true,
	"github.com/go-pg/pg":                           true,
	"github.com/aws/aws-sdk-go-v2/service/dynamodb": true,
	"github.com/opensearch-project/opensearch-go":   true,

	// Redis.
	"github.com/redis/go-redis":       true,
	"github.com/go-redis/redis":       true,
	"github.com/gomodule/redigo":      true,
	"github.com/redis/rueidis":        true,
	"github.com/mediocregopher/radix": true,
	"github.com/valkey-io/valkey-go":  true,

	// Queues.
	"github.com/rabbitmq/amqp091-go":                               true,
	"github.com/streadway/amqp":                                    true,
	"github.com/segmentio/kafka-go":                                true,
	"github.com/IBM/sarama":                                        true,
	"github.com/Shopify/sarama":                                    true,
	"github.com/twmb/franz-go":                                     true,
	"github.com/confluentinc/confluent-kafka-go":                   true,
	"github.com/nats-io/nats.go":                                   true,
	"github.com/nsqio/go-nsq":                                      true,
	"github.com/apache/pulsar-client-go":                           true,
	"github.com/go-stomp/stomp":                                    true,
	"github.com/aws/aws-sdk-go-v2/service/sqs":                     true,
	"cloud.google.com/go/pubsub":                                   true,
	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus": true,
}

// IsClient reports whether importPath is an infrastructure client's
// module or a package below it.
func IsClient(importPath string) bool {
	for client := range clients {
		if importPath == client || strings.HasPrefix(importPath, client+"/") {
			return true
		}
	}
	return false
}

// RequiresClient reports whether the go.mod with the content goMod
// directly requires an infrastructure client, in any major version; an
// "// indirect" requirement does not count. path is the file's name, used
// in the error returned when goMod does not parse.
func RequiresClient(path string, goMod []byte) (bool, error) {
	f, err := modfile.ParseLax(path, goMod, nil)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", path, err)
	}
	for _, r := range f.Require {
		prefix, _, ok := module.SplitPathVersion(r.Mod.Path)
		if ok && !r.Indirect && clients[prefix] {
			return true, nil
		}
	}
	return false, nil
}
