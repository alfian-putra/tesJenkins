package main

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type CRUDNote struct {
	DBConnector DBConnector
}

func NewCRUDNote() (*CRUDNote) {
	dbc, _ := NewDBConnector()
	
	return &CRUDNote{DBConnector: *dbc}
}

func (c CRUDNote) Create(note Note) error {	
	_,err := c.DBConnector.Collection.InsertOne(context.TODO(), note)
	return err
}
func (c CRUDNote) ReadAll() (*[]Note,error) {
	cursor,err:= c.DBConnector.Collection.Find(context.TODO(), bson.D{})

	if err!=nil {
		return nil,err
	}

	var res []Note
	if errParse := cursor.All(context.TODO(), &res); errParse!=nil {
		return nil,errParse
	}

	return &res,nil
}

func (c CRUDNote) Read(id string) (*Note,error) {
	obj_id, _ := bson.ObjectIDFromHex(id)

	filter := bson.D{{"_id",obj_id}}

	var note Note
	err:=c.DBConnector.Collection.FindOne(context.TODO(),filter).Decode(&note)

	if err!=nil {
		return nil,err
	}
	return &note,nil
}
func (c CRUDNote) Update(id string, note Note) error {
	obj_id, _ := bson.ObjectIDFromHex(id)
	_,err := c.DBConnector.Collection.UpdateByID(context.Background(), obj_id, bson.D{{"$set", note}})

	return err
}

func (c CRUDNote) Delete(id string) error {
	obj_id,_ := bson.ObjectIDFromHex(id)
	filter := bson.M{"_id": obj_id}
	_,err:=c.DBConnector.Collection.DeleteOne(context.Background(), filter)
	
	return err
}

func (c CRUDNote) Search(src string)  (*[]Note,error) {
	search := bson.D{{"$text", bson.D{{ "$search", src}}}}
	// search := bson.M{"content": bson.M{"$regex": src}}
	
	cursor, err:=c.DBConnector.Collection.Find(context.TODO(), search)

	if err!=nil {
		return nil,err
	}

	var res []Note
	if errParse := cursor.All(context.TODO(), &res); errParse!=nil {
		return nil, errParse
	}

	return &res,nil

}