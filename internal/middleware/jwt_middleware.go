package middleware

import (
    "fmt"
    "github.com/gofiber/fiber/v2"
    "github.com/golang-jwt/jwt/v5"
    "os"
    "strings"
)

func JWTProtected() fiber.Handler {
    return func(c *fiber.Ctx) error {
        authHeader := c.Get("Authorization")
        if !strings.HasPrefix(authHeader, "Bearer ") {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Token diperlukan"})
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")

        token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
            return []byte(os.Getenv("JWT_SECRET")), nil
        })

        if err != nil || !token.Valid {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Token tidak valid"})
        }

        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok || claims["user_id"] == nil {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Token tidak valid (claims error)"})
        }

        // Debug log
        fmt.Println("✅ Auth success | user_id:", claims["user_id"], "email:", claims["email"])

        c.Locals("user_id", claims["user_id"])
        c.Locals("email", claims["email"])
        c.Locals("role", claims["role"])

        return c.Next()
    }
}
