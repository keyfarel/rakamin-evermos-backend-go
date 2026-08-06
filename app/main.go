package main

import (
	"fmt"
	"log"
	"net/http"

	"rakamin/internal/core"
	"rakamin/internal/core/config"
	"rakamin/internal/core/middleware"
	"rakamin/internal/core/utils"
	
	"rakamin/internal/domain/auth"
	"rakamin/internal/domain/catalog"
	"rakamin/internal/domain/checkout"
	"rakamin/internal/domain/location"
	"rakamin/internal/domain/shop"

	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	db := config.ConnectDatabase()
	fmt.Println("Running GORM Auto-Migration...")

	db.AutoMigrate(
		&core.User{}, &core.Alamat{}, &core.Toko{}, &core.Category{},
		&core.Produk{}, &core.FotoProduk{}, &core.LogProduk{},
		&core.Trx{}, &core.DetailTrx{},
	)
	fmt.Println("✅ Database migration completed successfully!")

	// --- Initialize Clients ---
	wilayahClient := utils.NewWilayahClient()

	// --- Initialize Repositories ---
	userRepo := auth.NewUserRepository(db)
	categoryRepo := catalog.NewCategoryRepository(db)
	addressRepo := location.NewAlamatRepository(db)
	tokoRepo := shop.NewTokoRepository(db)
	productRepo := catalog.NewProductRepository(db)
	trxRepo := checkout.NewTrxRepository()
	logRepo := checkout.NewLogProdukRepository()

	// --- Initialize Services ---
	authService := auth.NewAuthService(userRepo)
	categoryService := catalog.NewCategoryService(categoryRepo)
	addressService := location.NewAddressService(addressRepo, wilayahClient)
	productService := catalog.NewProductService(productRepo, tokoRepo)
	trxService := checkout.NewTrxService(db, trxRepo, logRepo, productRepo, addressRepo)
	tokoService := shop.NewTokoService(tokoRepo) 

	// --- Initialize Handlers ---
	authHandler := auth.NewAuthHandler(authService)
	categoryHandler := catalog.NewCategoryHandler(categoryService)
	addressHandler := location.NewAddressHandler(addressService)
	productHandler := catalog.NewProductHandler(productService)
	trxHandler := checkout.NewTrxHandler(trxService)
	wilayahHandler := location.NewWilayahHandler(wilayahClient)
	tokoHandler := shop.NewTokoHandler(tokoService) 

	// Set up Router
	router := mux.NewRouter()

	// Serve Static OpenAPI YAML files
	router.PathPrefix("/openapi/").Handler(http.StripPrefix("/openapi/", http.FileServer(http.Dir("./docs/openapi/"))))

	// Serve Swagger UI
	router.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("/openapi/main.yaml"),
	))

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

	// User Profile
	api.HandleFunc("/profile", authHandler.UpdateProfile).Methods("PUT")
	api.HandleFunc("/users/{id}", authHandler.UpdateProfileByID).Methods("PUT")

	// Toko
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
	srv := &http.Server{
		Addr:    port,
		Handler: corsHandler(router),
	}

	// Initializing the server in a goroutine so that it won't block the graceful shutdown handling
	go func() {
		fmt.Printf("Server is running on port %s\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with a timeout of 10 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// The context is used to inform the server it has 10 seconds to finish the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}
