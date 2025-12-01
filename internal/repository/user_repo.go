package repository

import (
    "evermos-mini-project/internal/model"
    "evermos-mini-project/configs"
    "fmt"
)

// Membuat user baru
func CreateUser(user *model.User) error {
    fmt.Printf("💾 Saving user to DB: %+v\n", user)
    result := configs.DB.Create(user)
    if result.Error != nil {
        fmt.Printf("❌ DB Error: %v\n", result.Error)
        return result.Error
    }
    fmt.Printf("✅ User saved to DB successfully\n")
    return nil
}

// Mendapatkan user berdasarkan email
func GetUserByEmail(email string) (*model.User, error) {
    var user model.User
    fmt.Printf("🔎 GetUserByEmail called with: %s\n", email)
    result := configs.DB.Where("email = ?", email).First(&user)
    if result.Error != nil {
        fmt.Printf("❌ GetUserByEmail error: %v\n", result.Error)
    } else {
        fmt.Printf("✅ GetUserByEmail found: %+v\n", user)
    }
    return &user, result.Error
}

// Mendapatkan user berdasarkan ID
func GetUserByID(id string) (*model.User, error) {
    var user model.User
    fmt.Printf("🔎 GetUserByID called with: %s\n", id)
    result := configs.DB.First(&user, "id = ?", id)
    if result.Error != nil {
        fmt.Printf("❌ GetUserByID error: %v\n", result.Error)
    } else {
        fmt.Printf("✅ GetUserByID found: %+v\n", user)
    }
    return &user, result.Error
}

// Update user
func UpdateUser(user *model.User) error {
    fmt.Printf("🔁 Updating user in DB: %+v\n", user)
    result := configs.DB.Save(user)
    if result.Error != nil {
        fmt.Printf("❌ UpdateUser error: %v\n", result.Error)
        return result.Error
    }

    // Refresh the struct from DB to ensure timestamps/changes are loaded
    var refreshed model.User
    if err := configs.DB.First(&refreshed, "id = ?", user.ID).Error; err != nil {
        fmt.Printf("⚠️ Warning: failed to refresh user after update: %v\n", err)
    } else {
        fmt.Printf("✅ UpdateUser refreshed: %+v\n", refreshed)
        *user = refreshed
    }

    return nil
}
