package main

import (
    "go-ticket-api/config"
    "go-ticket-api/models"
    "go-ticket-api/routes"
    "log"

    "golang.org/x/crypto/bcrypt"
)

func main() {
    config.ConnectDB()

    // Auto migrate tables
    db := config.DB
    db.AutoMigrate(&models.User{}, &models.Schedule{})

    // Create dummy user for testing login (username: admin, password: admin123)
    var user models.User
    if err := db.Where("username = ?", "admin").First(&user).Error; err != nil {
        hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
        db.Create(&models.User{Username: "admin", PasswordHash: string(hashedPassword)})
        log.Println("Dummy user created: admin/admin123")
    }

    r := routes.SetupRouter()
    r.Run(":8080")
}
