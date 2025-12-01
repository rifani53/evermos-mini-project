package main

import (
    "evermos-mini-project/configs"
    "evermos-mini-project/internal/handler"
    "evermos-mini-project/internal/middleware"
    "evermos-mini-project/internal/model"
    "github.com/gofiber/fiber/v2"
    "github.com/joho/godotenv"
    "log"
)

func main() {
    // Load environment variable dari .env
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

    // Inisialisasi koneksi database
    configs.InitDB()

    // Lakukan migrasi tabel setelah koneksi berhasil
    configs.DB.AutoMigrate(&model.User{}, &model.Product{})

    // Inisialisasi aplikasi Fiber
    app := fiber.New()

    // ==== AUTH ====
    app.Post("/api/register", handler.RegisterHandler)
    app.Post("/api/login", handler.LoginHandler)

    // ==== USER ====
    app.Get("/api/me", middleware.JWTProtected(), handler.GetMyProfile)
    app.Put("/api/me", middleware.JWTProtected(), handler.UpdateMyProfile)

    // ==== PRODUK ====
    app.Post("/api/products", middleware.JWTProtected(), handler.CreateProductHandler)
    app.Get("/api/products", handler.GetAllProductsHandler)
    app.Get("/api/products/search", handler.SearchProductsHandler) 
    app.Get("/api/products/:id", handler.GetProductByIDHandler)
    app.Put("/api/products/:id", middleware.JWTProtected(), handler.UpdateProductHandler)
    app.Delete("/api/products/:id", middleware.JWTProtected(), handler.DeleteProductHandler)

    // Alias routes without /api to support clients using older paths
    app.Get("/products/search", handler.SearchProductsHandler)
    app.Get("/products", handler.GetAllProductsHandler)

    // Jalankan server di port 3000
    log.Fatal(app.Listen(":3000"))
}
