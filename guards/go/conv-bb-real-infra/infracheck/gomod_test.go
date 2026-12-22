package infracheck_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck"
)

// goMod is a module's go.mod followed by the given directives.
func goMod(directives string) []byte {
	return []byte("module example.com/shop\n\ngo 1.27\n\n" + directives + "\n")
}

func TestRequiresClient(t *testing.T) {
	tests := []struct {
		name    string
		require string
		want    bool
	}{
		{name: "no requirement needs nothing", require: "", want: false},
		{name: "a library is no client", require: "require github.com/google/uuid v1.6.0", want: false},

		{name: "pgx is a database driver", require: "require github.com/jackc/pgx/v5 v5.7.0", want: true},
		{name: "a path without a major version counts", require: "require github.com/jackc/pgx v3.6.2+incompatible", want: true},
		{name: "pq is a database driver", require: "require github.com/lib/pq v1.10.9", want: true},
		{name: "the MySQL driver counts", require: "require github.com/go-sql-driver/mysql v1.9.0", want: true},
		{name: "the SQL Server driver counts", require: "require github.com/microsoft/go-mssqldb v1.8.0", want: true},
		{name: "the MongoDB driver counts", require: "require go.mongodb.org/mongo-driver/v2 v2.0.0", want: true},
		{name: "the ClickHouse driver counts", require: "require github.com/ClickHouse/clickhouse-go/v2 v2.30.0", want: true},
		{name: "gocql is a database driver", require: "require github.com/gocql/gocql v1.7.0", want: true},
		{name: "the old SQL Server driver counts", require: "require github.com/denisenkom/go-mssqldb v0.12.3", want: true},
		{name: "go-ora is a database driver", require: "require github.com/sijms/go-ora/v2 v2.8.0", want: true},
		{name: "godror is a database driver", require: "require github.com/godror/godror v0.46.0", want: true},
		{name: "the Apache Cassandra driver counts", require: "require github.com/apache/cassandra-gocql-driver/v2 v2.0.0", want: true},
		{name: "the Neo4j driver counts", require: "require github.com/neo4j/neo4j-go-driver/v5 v5.27.0", want: true},
		{name: "the Elasticsearch client counts", require: "require github.com/elastic/go-elasticsearch/v8 v8.17.0", want: true},
		{name: "the Couchbase client counts", require: "require github.com/couchbase/gocb/v2 v2.9.0", want: true},
		{name: "the GORM Postgres driver counts while pgx under it is indirect", require: "require (\n\tgorm.io/driver/postgres v1.5.11\n\tgithub.com/jackc/pgx/v5 v5.7.0 // indirect\n)", want: true},
		{name: "the GORM MySQL driver counts", require: "require gorm.io/driver/mysql v1.5.7", want: true},
		{name: "the GORM SQL Server driver counts", require: "require gorm.io/driver/sqlserver v1.5.4", want: true},
		{name: "the GORM ClickHouse driver counts", require: "require gorm.io/driver/clickhouse v0.6.1", want: true},
		{name: "the Bun Postgres driver counts", require: "require github.com/uptrace/bun/driver/pgdriver v1.2.8", want: true},
		{name: "go-pg is a database driver", require: "require github.com/go-pg/pg/v10 v10.14.0", want: true},
		{name: "the DynamoDB client counts", require: "require github.com/aws/aws-sdk-go-v2/service/dynamodb v1.39.0", want: true},
		{name: "the OpenSearch client counts", require: "require github.com/opensearch-project/opensearch-go/v4 v4.3.0", want: true},

		{name: "go-redis is a Redis client", require: "require github.com/redis/go-redis/v9 v9.7.0", want: true},
		{name: "go-redis under its old path counts", require: "require github.com/go-redis/redis/v8 v8.11.5", want: true},
		{name: "redigo is a Redis client", require: "require github.com/gomodule/redigo v1.9.2", want: true},
		{name: "rueidis is a Redis client", require: "require github.com/redis/rueidis v1.0.50", want: true},
		{name: "radix is a Redis client", require: "require github.com/mediocregopher/radix/v4 v4.1.4", want: true},
		{name: "valkey-go is a Redis client", require: "require github.com/valkey-io/valkey-go v1.0.52", want: true},

		{name: "amqp091 is a queue client", require: "require github.com/rabbitmq/amqp091-go v1.10.0", want: true},
		{name: "kafka-go is a queue client", require: "require github.com/segmentio/kafka-go v0.4.47", want: true},
		{name: "sarama is a queue client", require: "require github.com/IBM/sarama v1.43.0", want: true},
		{name: "franz-go is a queue client", require: "require github.com/twmb/franz-go v1.18.0", want: true},
		{name: "the Confluent Kafka client counts", require: "require github.com/confluentinc/confluent-kafka-go/v2 v2.6.0", want: true},
		{name: "NATS is a queue client", require: "require github.com/nats-io/nats.go v1.37.0", want: true},
		{name: "the SQS client counts", require: "require github.com/aws/aws-sdk-go-v2/service/sqs v1.37.0", want: true},
		{name: "the Pub/Sub client counts", require: "require cloud.google.com/go/pubsub v1.45.0", want: true},
		{name: "the old AMQP client counts", require: "require github.com/streadway/amqp v1.1.0", want: true},
		{name: "sarama under its old path counts", require: "require github.com/Shopify/sarama v1.38.1", want: true},
		{name: "go-nsq is a queue client", require: "require github.com/nsqio/go-nsq v1.1.0", want: true},
		{name: "the Pulsar client counts", require: "require github.com/apache/pulsar-client-go v0.14.0", want: true},
		{name: "go-stomp is a queue client", require: "require github.com/go-stomp/stomp/v3 v3.1.3", want: true},
		{name: "the Service Bus client counts", require: "require github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus v1.7.0", want: true},

		{name: "a client in a require block counts", require: "require (\n\tgithub.com/google/uuid v1.6.0\n\tgithub.com/lib/pq v1.10.9\n)", want: true},
		{name: "an indirect client does not count", require: "require github.com/jackc/pgx/v5 v5.7.0 // indirect", want: false},
		{name: "an indirect client in a block does not count", require: "require (\n\tgithub.com/google/uuid v1.6.0\n\tgithub.com/lib/pq v1.10.9 // indirect\n)", want: false},

		{name: "a path that only shares a prefix does not count", require: "require github.com/jackc/pgx-gofrs-uuid v0.0.0-20230224015001-1d428863c2e2", want: false},
		{name: "another module under an SDK does not count", require: "require github.com/aws/aws-sdk-go-v2/service/s3 v1.70.0", want: false},
		{name: "the cgo SQLite driver has nothing to start", require: "require github.com/mattn/go-sqlite3 v1.14.24", want: false},
		{name: "the Go SQLite driver has nothing to start", require: "require modernc.org/sqlite v1.34.0", want: false},
		{name: "the GORM SQLite driver has nothing to start", require: "require gorm.io/driver/sqlite v1.5.7", want: false},
		{name: "GORM itself is no client", require: "require gorm.io/gorm v1.25.12", want: false},
		{name: "sqlmock is a fake", require: "require github.com/DATA-DOG/go-sqlmock v1.5.2", want: false},
		{name: "miniredis is a fake", require: "require github.com/alicebob/miniredis/v2 v2.41.0", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := infracheck.RequiresClient("go.mod", goMod(tc.require))

			require.NoError(t, err, "expected the go.mod to parse")
			require.Equal(t, tc.want, got, "expected whether a client is required to match")
		})
	}
}

func TestRequiresClient_AGoModThatDoesNotParseIsAnErrorNamingIt(t *testing.T) {
	_, err := infracheck.RequiresClient("svc/go.mod", goMod("require ("))

	require.ErrorContains(t, err, "svc/go.mod", "expected an error naming the go.mod")
}
