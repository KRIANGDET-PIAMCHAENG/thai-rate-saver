package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type APIResponse struct {
	Bitcoin struct {
		THB float64 `json:"thb"`
	} `json:"bitcoin"`
}

func main() {

	dbUrl := "postgres://myuser:mypassword@localhost:5432/thaidb"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, dbUrl)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n(Is your Docker container running?)", err)
	}

	defer conn.Close(context.Background())
	fmt.Println("Successfully connected to Postgres!")

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS bitcoin_thb (
		id SERIAL PRIMARY KEY,
		rate_thb DECIMAL(10, 2),
		recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
	_, err = conn.Exec(context.Background(), createTableSQL)
	if err != nil {
		log.Fatalf("Failed to create table: %v\n", err)
	}

	url := "https://api.coingecko.com/api/v3/simple/price?ids=bitcoin&vs_currencies=thb"
	
	client := http.Client{Timeout: 10 * time.Second} 
	resp, err := client.Get(url)
	if err != nil {
		log.Fatalf("Failed to get API: %v\n", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var data APIResponse
	if err := json.Unmarshal(body, &data); err != nil {
		log.Fatalf("Failed to parse JSON: %v\n", err)
	}

	price := data.Bitcoin.THB
	fmt.Printf("Current Bitcoin Price: %.2f THB\n", price)

	insertSQL := "INSERT INTO bitcoin_thb (rate_thb) VALUES ($1)"
	_, err = conn.Exec(context.Background(), insertSQL, price)
	if err != nil {
		log.Fatalf("Failed to insert data: %v\n", err)
	}

	fmt.Println("Data saved to database successfully.")
}