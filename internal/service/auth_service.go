package service

import (
    "errors"
    "evermos-mini-project/configs"
    "evermos-mini-project/internal/model"
    "fmt"
    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
    "golang.org/x/crypto/bcrypt"
    "os"
    "strings"
    "time"
)

func Register(name, email, phone, password string) (*model.User, error) {
    fmt.Printf("🔍 Register called with: name=%s, email=%s, phone=%s\n", name, email, phone)

    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }

    user := &model.User{
        ID:        uuid.New(),
        Name:      name,
        Email:     email,
        Phone:     phone,
        Password:  string(hashedPassword),
        Role:      "user",
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }

    fmt.Printf("📝 User object before save: %+v\n", user)

    if err := configs.DB.Create(user).Error; err != nil {
        fmt.Printf("❌ Error creating user: %v\n", err)
        return nil, err
    }

    fmt.Printf("✅ User saved successfully\n")
    return user, nil
}

func Login(email, password string) (string, error) {
    var user model.User

    fmt.Println("🔑 Attempt login with email:", email)

    // Case-insensitive email search
    result := configs.DB.Where("LOWER(email) = ?", strings.ToLower(email)).First(&user)
    if result.Error != nil {
        fmt.Println("❌ Email not found:", result.Error)
        return "", errors.New("email tidak ditemukan")
    }

    fmt.Printf("👤 Found user: %+v\n", user)

    // Check password
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
        fmt.Println("❌ Wrong password")
        return "", errors.New("password salah")
    }

    // Generate JWT token
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "user_id": user.ID.String(),
        "email":   user.Email,
        "role":    user.Role,
        "exp":     time.Now().Add(24 * time.Hour).Unix(),
    })

    tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
    if err != nil {
        return "", err
    }

    return tokenString, nil
}
