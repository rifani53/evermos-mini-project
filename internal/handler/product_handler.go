package handler

import (
	"evermos-mini-project/internal/model"
	"evermos-mini-project/internal/repository"
	"fmt" // ✅ Diperlukan untuk debug print
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"strconv"
	"strings"
	"time"
)

type CreateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

func CreateProductHandler(c *fiber.Ctx) error {
	var req CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format data salah"})
	}

	product := &model.Product{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := repository.CreateProduct(product); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menyimpan produk"})
	}

	return c.JSON(product)
}

func GetAllProductsHandler(c *fiber.Ctx) error {
	products, err := repository.GetAllProducts()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil produk"})
	}
	return c.JSON(products)
}

func GetProductByIDHandler(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	product, err := repository.GetProductByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Produk tidak ditemukan"})
	}

	return c.JSON(product)
}

type UpdateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

func UpdateProductHandler(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	var req UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Format data salah"})
	}

	product, err := repository.GetProductByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Produk tidak ditemukan"})
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	product.UpdatedAt = time.Now()

	if err := repository.UpdateProduct(product); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengupdate produk"})
	}

	return c.JSON(product)
}

func DeleteProductHandler(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	if err := repository.DeleteProduct(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal menghapus produk"})
	}

	return c.JSON(fiber.Map{"message": "Produk berhasil dihapus"})
}

//
// 🔎 SEARCH / FILTER + SORT + PAGINATION
//
func SearchProductsHandler(c *fiber.Ctx) error {
	fmt.Println("SearchProductsHandler called ✅") // Debug log

	name := strings.TrimSpace(c.Query("name"))
	minPriceStr := c.Query("min_price")
	maxPriceStr := c.Query("max_price")
	sortBy := c.Query("sort_by") // "name" atau "price"
	order := c.Query("order")    // "asc" atau "desc"
	pageStr := c.Query("page", "1")
	limitStr := c.Query("limit", "10")

	minPrice, _ := strconv.ParseFloat(minPriceStr, 64)
	maxPrice, _ := strconv.ParseFloat(maxPriceStr, 64)
	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	products, err := repository.FilterProductsWithPagination(name, minPrice, maxPrice, sortBy, order, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mencari produk"})
	}

	return c.JSON(products)
}
