package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// GET    /health              - Health check
// GET    /api/produk          - Get all produk
// POST   /api/produk          - Create produk
// GET    /api/produk/{id}     - Get produk by ID
// PUT    /api/produk/{id}     - Update produk
// DELETE /api/produk/{id}     - Delete produk

type Product struct {
	ID    int    `json:"id"`
	Nama  string `json:"nama"`
	Harga int    `json:"harga"`
	Stok  int    `json:"stok"`
}

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var products = []Product{
	Product{ID: 1, Nama: "Kopi", Harga: 20000, Stok: 5},
	Product{ID: 2, Nama: "Susu", Harga: 10000, Stok: 15},
	Product{ID: 3, Nama: "Karamel", Harga: 25000, Stok: 25},
}

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Api Running",
		"status":  "OK",
	})
}

func HandlerProdukUpdate(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")
	idproduk, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid Produk ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		for _, produk := range products {
			if produk.ID == idproduk {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(produk)
				return
			}
		}
		http.Error(w, "Produk belum ada", http.StatusNotFound)

	case http.MethodPut:
		// update produk
		var produk Product
		json.NewDecoder(r.Body).Decode(&produk)

		// belum ada validasi lanjutan
		for index, data := range products {
			if data.ID == idproduk {
				produk.ID = idproduk
				products[index] = produk
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"message": "Data berhasil diupdate",
		})

	case http.MethodDelete:

		w.Header().Set("Content-Type", "application/json")
		for index, data := range products {
			if data.ID == idproduk {
				// index ini harus dihapus
				products = append(products[:index], products[index+1:]...)
				json.NewEncoder(w).Encode(map[string]any{
					"message": "Data berhasil dihapus",
				})
			}
		}
	}
}

func HandlerProduk(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		// get all produk
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)

	case http.MethodPost:
		// store produk
		w.Header().Set("Content-Type", "application/json")
		var produk Product
		err := json.NewDecoder(r.Body).Decode(&produk)
		if err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		// get last id
		lastProduk := products[len(products)-1]
		produk.ID = lastProduk.ID + 1
		products = append(products, produk)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"message": "Data berhasil ditambahkan",
		})
	}

}

// * **GET** `/categories` → Ambil semua kategori
// * **POST** `/categories` → Tambah kategori
// * **PUT** `/categories/{id}` → Update kategori
// * **GET** `/categories/{id}` → Ambil detail satu kategori
// * **DELETE** `/categories/{id}` → Hapus kategori

var categories = []Category{
	{ID: 1, Name: "Makanan", Description: "berisi kategori makanan"},
	{ID: 2, Name: "Minuman", Description: "berisi kategori minuman"},
}

func HandlerCategory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(categories)

	case http.MethodPost:

		w.Header().Set("Content-Type", "application/json")
		var category Category
		err := json.NewDecoder(r.Body).Decode(&category)
		if err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		// get last id
		lastCategory := categories[len(categories)-1]
		category.ID = lastCategory.ID + 1
		categories = append(categories, category)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]any{
			"message": "Data berhasil ditambahkan",
		})

	}
}
func HandlerCategoryUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idcategory, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid Category ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:

		for _, category := range categories {
			if category.ID == idcategory {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(category)
				return
			}
		}
		http.Error(w, "Category belum ada", http.StatusNotFound)

	case http.MethodPut:
		// update category
		var category Category
		json.NewDecoder(r.Body).Decode(&category)

		// belum ada validasi lanjutan
		for index, data := range categories {
			if data.ID == idcategory {
				category.ID = idcategory
				categories[index] = category
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"message": "Kategori berhasil diupdate",
		})

	case http.MethodDelete:

		w.Header().Set("Content-Type", "application/json")
		for index, data := range categories {
			if data.ID == idcategory {
				// index ini harus dihapus
				categories = append(categories[:index], categories[index+1:]...)
				json.NewEncoder(w).Encode(map[string]any{
					"message": "Kategori berhasil dihapus",
				})
			}
		}

	}
}
