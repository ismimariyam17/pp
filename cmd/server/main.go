package main

import (
	"log"
	"net/http"

	handle "github.com/Dzox13524/PA_Funcpro_Kel12/internal/handler"
	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/middleware"
	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/platform/database"
	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/repository"
	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/response"
	"github.com/Dzox13524/PA_Funcpro_Kel12/internal/service"
)

func main() {
	// Konfigurasi database
	db := database.NewConnection()

	// --- Inisialisasi Dependency USER ---
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handle.NewUserHandler(userService)

	// --- Inisialisasi Dependency PRODUCT (Baru) ---
	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo)
	productHandler := handle.NewProductHandler(productService)

	// Konfigurasi console
	log.SetFlags(0)

	mux := http.NewServeMux()

	// --- Routes USER ---
	mux.HandleFunc("POST /users", userHandler.HandleCreateUser)
	mux.HandleFunc("GET /users", userHandler.HandleGetUserByID)

	// --- Routes MARKET / PRODUCTS (Baru) ---
	mux.HandleFunc("POST /api/v1/market/products", productHandler.HandleCreateProduct)
	mux.HandleFunc("GET /api/v1/market/products", productHandler.HandleGetAllProducts)
	mux.HandleFunc("GET /api/v1/market/products/{id}", productHandler.HandleGetProductByID)
	mux.HandleFunc("PATCH /api/v1/market/products/{id}", productHandler.HandleUpdateProduct)
	mux.HandleFunc("DELETE /api/v1/market/products/{id}", productHandler.HandleDeleteProduct)
	mux.HandleFunc("POST /api/v1/market/products/{id}/upload-url", productHandler.HandleUploadURL)

	// --- Route Ping (Health Check) ---
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		type User struct {
			ID   string
			Name string
		}
		user := User{ID: "123", Name: "John Doe"}
		response.WriteJSON(w, http.StatusOK, "succes", user)
	})

	var finalHandler http.Handler = mux
	finalHandler = middleware.Logging(finalHandler)

	log.Println("Server running on port 8080")
	http.ListenAndServe(":8080", finalHandler)
}