// ROUTING PRODUK
app.Post("/products", middleware.JWTProtected(), handler.CreateProductHandler)
app.Get("/products", handler.GetAllProductsHandler)

// ✅ Pastikan ini ditaruh sebelum /products/:id
app.Get("/products/search", handler.SearchProductsHandler)

app.Get("/products/:id", handler.GetProductByIDHandler)
app.Put("/products/:id", middleware.JWTProtected(), handler.UpdateProductHandler)
app.Delete("/products/:id", middleware.JWTProtected(), handler.DeleteProductHandler)
