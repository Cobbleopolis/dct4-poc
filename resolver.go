package main

import (
	"github.com/99designs/gqlgen/graphql"
	"github.com/cobbleopolis/dragoncontimer/ent"
	"github.com/cobbleopolis/dragoncontimer/pubsub"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	client  *ent.Client
	Brokers *pubsub.ModelBrokers
}

func NewSchema(client *ent.Client) graphql.ExecutableSchema {
	var brokers *pubsub.ModelBrokers = pubsub.NewModelBrokers()

	client.Station.Use(pubsub.PublishOnOp(ent.OpCreate, brokers.StationCreate))
	client.Station.Use(pubsub.PublishOnOp(ent.OpUpdate|ent.OpUpdateOne, brokers.StationUpdate))

	return NewExecutableSchema((Config{
		Resolvers: &Resolver{client, brokers},
	}))
}
