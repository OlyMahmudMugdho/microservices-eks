package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Order struct {
	ID     string `json:"id,omitempty" bson:"_id,omitempty"`
	Item   string `json:"item" bson:"item"`
	Amount int    `json:"amount" bson:"amount"`
}

var collection *mongo.Collection

func main() {
	clientOptions := options.Client().ApplyURI(os.Getenv("MONGO_URI"))
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	collection = client.Database("orderdb").Collection("orders")

	http.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			var o Order
			json.NewDecoder(r.Body).Decode(&o)
			res, _ := collection.InsertOne(context.TODO(), o)
			o.ID = fmt.Sprintf("%v", res.InsertedID)
			json.NewEncoder(w).Encode(o)
		} else {
			cursor, _ := collection.Find(context.TODO(), bson.M{})
			var orders []Order
			cursor.All(context.TODO(), &orders)
			json.NewEncoder(w).Encode(orders)
		}
	})

	log.Println("Order Service on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
