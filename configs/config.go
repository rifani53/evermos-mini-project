package configs

import (
    "evermos-mini-project/internal/model" // penting: agar bisa auto migrate
    "fmt"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "os"
)

var DB *gorm.DB

func InitDB() {
    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASS"),
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_NAME"))

    fmt.Println("🔍 DSN:", dsn)

    var err error
    DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        fmt.Println("❌ ERROR:", err)
        panic("gagal koneksi ke database")
    }

    // ✅ DropTableIfExists & AutoMigrate: membuat tabel dari awal
    err = DB.Migrator().DropTable(&model.User{}, &model.Store{})
    if err != nil {
        fmt.Println("⚠️ DropTable warning:", err)
    }

    err = DB.AutoMigrate(&model.User{}, &model.Store{})
    if err != nil {
        fmt.Println("❌ AutoMigrate error:", err)
        panic("gagal migrasi tabel")
    }

    fmt.Println("✅ Koneksi DB & migrasi sukses")
}
