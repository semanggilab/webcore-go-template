package deps

import (
	postgres "github.com/webcore-go/lib-postgres"
	"github.com/webcore-go/webcore/adapter/auth/apikey"
	"github.com/webcore-go/webcore/adapter/authstore/yaml"
	"github.com/webcore-go/webcore/app/core"
	// "github.com/webcore-go/lib-mysql"
	// "github.com/webcore-go/lib-mongo"
	// "github.com/webcore-go/lib-redis"
	// "github.com/webcore-go/lib-kafka"
	// "github.com/webcore-go/lib-pubsub"
)

var APP_LIBRARIES = map[string]core.LibraryLoader{
	"database:postgres": &postgres.PostgresLoader{},
	// "database:mysql": &mysql.MysqlLoader{},
	// "database:sqlite": &mysql.SqliteLoader{},
	// "database:mongodb": &mongo.MongoLoader{},
	// "redis":           &redis.RedisLoader{},
	// "kafka:producer":           &kafka.KafkaProducerLoader{},
	// "kafka:consumer":           &kafka.KafkaConsumerLoader{},
	// "pubsub":                &pubsub.PubSubLoader{},
	"authstorage:yaml":      &yaml.YamlLoader{},
	"authentication:apikey": &apikey.ApiKeyLoader{},
	// "authentication:basic":  &basic.BasicAuthLoader{},

	// Add your library here
}
