package handler

import (
    "encoding/json"
    "evermos-mini-project/internal/service"
    "fmt"
    "github.com/gofiber/fiber/v2"
    "strings"
)

type RegisterRequest struct {
    Name     string `json:"name"`
    Email    string `json:"email"`
    Phone    string `json:"phone"`
    Password string `json:"password"`
}

func RegisterHandler(c *fiber.Ctx) error {
    var req RegisterRequest
    
    // Debug: Log raw body
    fmt.Printf("📨 Raw body: %s\n", string(c.Body()))
    fmt.Printf("📨 Content-Type: %s\n", c.Get("Content-Type"))
    
    
    // Jika masih kosong, coba parse manual dari JSON
    if req.Name == "" && req.Email == "" {
        var body map[string]interface{}
        if err := json.Unmarshal(c.Body(), &body); err == nil {
            if name, ok := body["name"].(string); ok {
                req.Name = name
            }
            if email, ok := body["email"].(string); ok {
                req.Email = email
            }
            if phone, ok := body["phone"].(string); ok {
                req.Phone = phone
            }
            if password, ok := body["password"].(string); ok {
                req.Password = password
            }
        }
    }
    
    // Trim spaces
    req.Name = strings.TrimSpace(req.Name)
    req.Email = strings.TrimSpace(req.Email)
    req.Phone = strings.TrimSpace(req.Phone)
    req.Password = strings.TrimSpace(req.Password)

    fmt.Printf("Parsed register request: %+v\n", req)

    // Validate required fields
    if req.Name == "" || req.Email == "" || req.Phone == "" || req.Password == "" {
        return c.Status(400).JSON(fiber.Map{"error": "name, email, phone, and password are required"})
    }

    user, err := service.Register(req.Name, req.Email, req.Phone, req.Password)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "message": "User registered successfully",
        "user":    user,
    })
}
type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func LoginHandler(c *fiber.Ctx) error {
    var req LoginRequest

    // Debug raw body & content-type
    fmt.Printf("📨 Raw body (login): %s\n", string(c.Body()))
    fmt.Printf("📨 Content-Type (login): %s\n", c.Get("Content-Type"))

    // Try BodyParser first
    if err := c.BodyParser(&req); err != nil {
        fmt.Printf("❌ Login BodyParser error: %v\n", err)
    }

    // Fallback: try JSON unmarshal
    if req.Email == "" {
        var body map[string]interface{}
        if err := json.Unmarshal(c.Body(), &body); err == nil {
            if email, ok := body["email"].(string); ok {
                req.Email = email
            }
            if password, ok := body["password"].(string); ok {
                req.Password = password
            }
        }
    }

    // Fallback: try form values (x-www-form-urlencoded)
    if req.Email == "" {
        if v := c.FormValue("email"); v != "" {
            req.Email = v
        }
        if v := c.FormValue("password"); v != "" {
            req.Password = v
        }
    }

    fmt.Printf("Parsed login request: %+v\n", req)

    token, err := service.Login(req.Email, req.Password)
    if err != nil {
        return c.Status(401).JSON(fiber.Map{"error": err.Error()})
    }

    return c.JSON(fiber.Map{
        "token": token,
    })
}
