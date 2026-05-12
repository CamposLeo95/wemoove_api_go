package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectMongo() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Erro ao carregar .env")
	}

	user := os.Getenv("USERMONGO")
	password := os.Getenv("PASSWORDMONGO")
	database := os.Getenv("DATABASE")

	uri := fmt.Sprintf(
		"mongodb+srv://%s:%s@cluster0.l1ygx.mongodb.net/%s?retryWrites=true&w=majority&appName=Cluster0",
		user,
		password,
		database,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	defer cancel()

	client, err := mongo.Connect(
		ctx,
		options.Client().ApplyURI(uri),
	)

	if err != nil {
		log.Fatal("Erro ao conectar Mongo:", err)
	}

	// ping
	err = client.Ping(context.Background(), nil)

	if err != nil {
		log.Fatal("Erro ao pingar Mongo:", err)
	}

	fmt.Println("✅ Mongo conectado")

	DB = client.Database(database)

	// keep alive
	go keepAlive(client)
}

func keepAlive(client *mongo.Client) {

	ticker := time.NewTicker(30 * time.Minute)

	defer ticker.Stop()

	for range ticker.C {

		fmt.Println("🏓 Ping Mongo")

		err := client.Ping(context.Background(), nil)

		if err != nil {
			fmt.Println("❌ Erro ping Mongo:", err)
		}
	}
}