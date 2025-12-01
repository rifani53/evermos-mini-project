package repository

import (
    "evermos-mini-project/configs"
    "evermos-mini-project/internal/model"
    "github.com/google/uuid"
    "strings"
)

func CreateProduct(product *model.Product) error {
    return configs.DB.Create(product).Error
}

func GetAllProducts() ([]model.Product, error) {
    var products []model.Product
    err := configs.DB.Find(&products).Error
    return products, err
}

func GetProductByID(id uuid.UUID) (*model.Product, error) {
    var product model.Product
    err := configs.DB.First(&product, "id = ?", id).Error
    return &product, err
}

func DeleteProduct(id uuid.UUID) error {
    return configs.DB.Delete(&model.Product{}, "id = ?", id).Error
}

func UpdateProduct(product *model.Product) error {
    return configs.DB.Save(product).Error
}

//
// ===========================================================
// FILTER + SORTING + PAGINATION (Tugas 11, 12, 13 Sekaligus)
// ===========================================================
//
func FilterProductsWithPagination(
    name string,
    minPrice, maxPrice float64,
    sortBy, order string,
    limit, offset int,
) ([]model.Product, error) {

    var products []model.Product
    db := configs.DB

    // Filtering
    if name != "" {
        db = db.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(name)+"%")
    }
    if minPrice > 0 {
        db = db.Where("price >= ?", minPrice)
    }
    if maxPrice > 0 {
        db = db.Where("price <= ?", maxPrice)
    }

    // Sorting
    if sortBy != "" {
        validSortColumns := map[string]bool{"name": true, "price": true}
        if !validSortColumns[sortBy] {
            sortBy = "name"
        }

        if order != "asc" && order != "desc" {
            order = "asc"
        }

        db = db.Order(sortBy + " " + order)
    }

    // Pagination
    db = db.Limit(limit).Offset(offset)

    // Ambil hasil query
    err := db.Find(&products).Error
    return products, err
}
