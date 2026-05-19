package main

import (
	"fmt"
	"os"

	_ "go.mongodb.org/mongo-driver/v2/mongo"
	_ "gopkg.in/yaml.v3"

	"github.com/joho/godotenv"
)


type MongoDB struct {
	Uri 		string	  `yaml:"uri"`
	Database  	string	  `yaml:"database"`
	Collection 	string	  `yaml:"collection"`
}
type Config struct {
	MongoDB 	MongoDB	  `yaml:"mongodb"`
}

func GetConfig() (*Config, error) {

	// // load .env file from given path
	// // we keep it empty it will load .env from current directory
	errLoad := godotenv.Load(".env")

	if errLoad != nil {
		fmt.Println("Error loading .env file")
	}

	
	Uri := os.Getenv("MONGO_DB_URI")
	Database := os.Getenv("MONGO_DB_Database")
	Collection := os.Getenv("MONGO_DB_Collection")

	mongo := MongoDB{Uri: Uri, Database: Database, Collection: Collection}

	conf := Config{MongoDB: mongo}

	fmt.Println("uri : ", os.Getenv("MONGO_DB_URI"))
	fmt.Println(conf.MongoDB.Uri)

	return &conf,nil
}
