package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/microsoft/go-mssqldb"
)

var db *sql.DB

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

func main() {
	var err error
	connString := fmt.Sprintf(
		"sqlserver://%s:%s@%s?database=%s",
		os.Getenv("lek"),
		os.Getenv("P@ssw0rd"),
		os.Getenv("10.100.33.68"),
		os.Getenv("sample-db"),
	)

	db, err = sql.Open("sqlserver", connString)
	if err != nil {
		log.Fatal("Open error:", err)
	}

	if err = db.PingContext(context.Background()); err != nil {
		log.Fatal("Ping error:", err)
	}

	http.HandleFunc("/products", handleProducts)
	fmt.Println("Listening on :8088")
	http.ListenAndServe(":8088", nil)
}

func handleProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		rows, err := db.QueryContext(context.Background(), "SELECT id, name, price FROM products")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var items []Product
		for rows.Next() {
			var p Product
			rows.Scan(&p.ID, &p.Name, &p.Price)
			items = append(items, p)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
		return
	}

	if r.Method == http.MethodPost {
		var p Product
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		_, err := db.ExecContext(context.Background(),
			"INSERT INTO products (name, price) VALUES (@p1, @p2)",
			p.Name, p.Price)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.WriteHeader(201)
		w.Write([]byte("Created"))
		return
	}

	http.Error(w, "method not allowed", 405)
}
