package main

import "go.mongodb.org/mongo-driver/v2/bson"

type Note struct {
    ID       		bson.ObjectID 	`bson:"_id,omitempty" json:"_id,omitempty"`
    DateCreated		string			`bson:"date-created" json:"date-created"`
	DateModified	string			`bson:"date-modified" json:"date-modified"`
	Content			string			`bson:"content" json:"content"`
}

type Response struct {
	Status string 		`json:"status"`
	Detail string		`json:"detail"`
}