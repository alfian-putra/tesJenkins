package main

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type DBConnector struct {
	DBClient mongo.Client
	Collection mongo.Collection
}

func NewDBConnector() (*DBConnector,error) {
	conf, err := GetConfig()
	if err!=nil {
		return nil, err
	}


	client, _ := mongo.Connect(options.Client().ApplyURI(conf.MongoDB.Uri))
	Collection := client.Database(conf.MongoDB.Database).Collection(conf.MongoDB.Collection)

	indexModel := mongo.IndexModel{Keys: bson.D{{"content","text"}}}

	_, errIdx := Collection.Indexes().CreateOne(context.TODO(), indexModel)

	if errIdx!=nil {
		return nil, errIdx
	}
	return &DBConnector{DBClient: *client, Collection: *Collection},nil
}
