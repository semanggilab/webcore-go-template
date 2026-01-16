package main

import (
	"github.com/webcore-go/lib-postgres"
	"github.com/webcore-go/webcore/app/core"
	"github.com/webcore-go/webcore/lib/auth/apikey"
	"github.com/webcore-go/webcore/lib/authstore/yaml"
	// "github.com/webcore-go/lib-mysql"
	// "github.com/webcore-go/lib-mongo"
	// "github.com/webcore-go/lib-redis"
	// "github.com/webcore-go/lib-pubsub"
)

var APP_LIBRARIES = map[string]core.LibraryLoader{
	"database:postgres": &postgres.PostgresLoader{},
	// "database:mongodb": &mongo.MongoLoader{},
	// "redis":           &redis.RedisLoader{},
	// "pubsub":                &pubsub.PubSubLoader{},
	"authstorage:yaml":      &yaml.YamlLoader{},
	"authentication:apikey": &apikey.ApiKeyLoader{},

	// Add your library here
}
