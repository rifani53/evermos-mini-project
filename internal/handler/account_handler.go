package handler

import (
    "fmt"
    "strings"
    "evermos-mini-project/internal/repository"
    "github.com/gofiber/fiber/v2"
)

func GetMyProfile(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(string)
    user, err := repository.GetUserByID(userID)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "User tidak ditemukan"})
    }

    return c.JSON(user)
}

type UpdateUserRequest struct {
    Name  string `json:"name"`
    Phone string `json:"phone"`
}

func UpdateMyProfile(c *fiber.Ctx) error {
    userID := c.Locals("user_id").(string)
    user, err := repository.GetUserByID(userID)
    if err != nil {
        return c.Status(404).JSON(fiber.Map{"error": "User tidak ditemukan"})
    }

    var req UpdateUserRequest
    // Log raw body and content-type for debugging
    fmt.Printf("📨 Raw body (update): %s\n", string(c.Body()))
    fmt.Printf("📨 Content-Type (update): %s\n", c.Get("Content-Type"))

    if err := c.BodyParser(&req); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Format data salah"})
    }

    // Trim inputs
    req.Name = strings.TrimSpace(req.Name)
    req.Phone = strings.TrimSpace(req.Phone)

    // Only update fields that are provided (non-empty) to avoid clearing existing data
    if req.Name != "" {
        user.Name = req.Name
    }
    if req.Phone != "" {
        user.Phone = req.Phone
    }

    if err := repository.UpdateUser(user); err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "Gagal update data"})
    }

    // Re-fetch user to ensure we return the latest data
    refreshed, err := repository.GetUserByID(user.ID.String())
    if err == nil {
        user = refreshed
    } else {
        fmt.Printf("⚠️ Could not re-fetch user after update: %v\n", err)
    }

    return c.JSON(user)
}
