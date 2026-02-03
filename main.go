package main

import (
	"fmt"
	"kasir-api/internal/handlers"
	"net/http"
	"os"
)

// GET    /health              - Health check
// GET    /api/produk          - Get all produk
// POST   /api/produk          - Create produk
// GET    /api/produk/{id}     - Get produk by ID
// PUT    /api/produk/{id}     - Update produk
// DELETE /api/produk/{id}     - Delete produk

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello ini adalah aplikasi produk api"))
	})
	mux.HandleFunc("/health", handlers.Health)
	mux.HandleFunc("/api/produk", handlers.HandlerProduk)
	mux.HandleFunc("/api/produk/{id}", handlers.HandlerProdukUpdate)
	mux.HandleFunc("/api/categories", handlers.HandlerCategory)
	mux.HandleFunc("/api/categories/{id}", handlers.HandlerCategoryUpdate)

	PORT := os.Getenv("PORT")
	fmt.Println("Running on port " + PORT)
	fmt.Println("Open url http://127.0.0.1:" + PORT)
	http.ListenAndServe(":"+PORT, mux)

}
