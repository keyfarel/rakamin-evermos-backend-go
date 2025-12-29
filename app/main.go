package main

import (
	"fmt"
	"log"
	"net/http"

	"rakamin/internal/config"
	"rakamin/internal/entity"
	"rakamin/internal/handler"
	"rakamin/internal/middleware"
	"rakamin/internal/repository"
	"rakamin/internal/service"
	"rakamin/internal/utils"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "rakamin/docs"
)

// @title Rakamin Evermos API
// @version 1.0
// @description API Lengkap Rakamin Virtual Internship
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	db := config.ConnectDatabase()
	fmt.Println("Running GORM Auto-Migration...")

	db.AutoMigrate(
		&entity.User{}, &entity.Alamat{}, &entity.Toko{}, &entity.Category{},
		&entity.Produk{}, &entity.FotoProduk{}, &entity.LogProduk{},
		&entity.Trx{}, &entity.DetailTrx{},
	)
	fmt.Println("✅ Database migration completed successfully!")

	// --- Initialize Clients ---
	wilayahClient := utils.NewWilayahClient()

	// --- Initialize Repositories ---
	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	addressRepo := repository.NewAlamatRepository(db)
	tokoRepo := repository.NewTokoRepository(db)
	productRepo := repository.NewProductRepository(db)
	trxRepo := repository.NewTrxRepository()
	logRepo := repository.NewLogProdukRepository()

	// --- Initialize Services ---
	authService := service.NewAuthService(userRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	addressService := service.NewAddressService(addressRepo, wilayahClient)
	productService := service.NewProductService(productRepo, tokoRepo)
	trxService := service.NewTrxService(db, trxRepo, logRepo, productRepo, addressRepo)
	tokoService := service.NewTokoService(tokoRepo) // NEW SERVICE

	// --- Initialize Handlers ---
	authHandler := handler.NewAuthHandler(authService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	addressHandler := handler.NewAddressHandler(addressService)
	productHandler := handler.NewProductHandler(productService)
	trxHandler := handler.NewTrxHandler(trxService)
	wilayahHandler := handler.NewWilayahHandler(wilayahClient)
	tokoHandler := handler.NewTokoHandler(tokoService) // NEW HANDLER

	// Set up Router
	router := mux.NewRouter()
	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// --- Public Routes ---
	router.HandleFunc("/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/categories", categoryHandler.GetAll).Methods("GET")
	router.HandleFunc("/products", productHandler.GetAll).Methods("GET")
	router.HandleFunc("/products/{id}", productHandler.GetByIDPublic).Methods("GET")
	// Wilayah
	router.HandleFunc("/api/provinsi", wilayahHandler.GetProvinces).Methods("GET")
	router.HandleFunc("/api/kota/{prov_id}", wilayahHandler.GetCities).Methods("GET")
	router.HandleFunc("/api/kecamatan/{kota_id}", wilayahHandler.GetDistricts).Methods("GET")
	router.HandleFunc("/api/kelurahan/{kec_id}", wilayahHandler.GetVillages).Methods("GET")

	// --- Protected routes ---
	api := router.PathPrefix("/api").Subrouter()
	api.Use(middleware.JWTMiddleware)

	// User Profile (NEW)
	api.HandleFunc("/profile", authHandler.UpdateProfile).Methods("PUT")
	api.HandleFunc("/users/{id}", authHandler.UpdateProfileByID).Methods("PUT")

	// Toko (NEW)
	api.HandleFunc("/my-shop", tokoHandler.UpdateMyToko).Methods("PUT")
	api.HandleFunc("/shops/{id}", tokoHandler.UpdateTokoByID).Methods("PUT")

	// User Address
	api.HandleFunc("/my-addresses", addressHandler.Create).Methods("POST")
	api.HandleFunc("/my-addresses", addressHandler.GetMyAddresses).Methods("GET")
	api.HandleFunc("/my-addresses/{id}", addressHandler.Update).Methods("PUT")
	api.HandleFunc("/my-addresses/{id}", addressHandler.Delete).Methods("DELETE")
	api.HandleFunc("/my-addresses/{id}/wilayah", addressHandler.GetWilayahDetail).Methods("GET")

	// Product
	api.HandleFunc("/my-products", productHandler.Create).Methods("POST")
	api.HandleFunc("/my-products/{id}", productHandler.GetMyProductByID).Methods("GET")
	api.HandleFunc("/my-products/{id}", productHandler.Update).Methods("PUT")
	api.HandleFunc("/my-products/{id}", productHandler.Delete).Methods("DELETE")

	// Transactions
	api.HandleFunc("/transactions", trxHandler.Create).Methods("POST")
	api.HandleFunc("/my-transactions", trxHandler.GetMyTransactions).Methods("GET")

	// Admin
	admin := router.PathPrefix("/api/admin").Subrouter()
	admin.Use(middleware.JWTMiddleware, middleware.AdminMiddleware)
	admin.HandleFunc("/categories", categoryHandler.Create).Methods("POST")
	admin.HandleFunc("/categories/{id}", categoryHandler.GetByID).Methods("GET")
	admin.HandleFunc("/categories/{id}", categoryHandler.Update).Methods("PUT")
	admin.HandleFunc("/categories/{id}", categoryHandler.Delete).Methods("DELETE")

	corsHandler := handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
	)
	
	port := ":8080"
	fmt.Printf("Server is running on port %s\n", port)
	log.Fatal(http.ListenAndServe(port, corsHandler(router)))
}