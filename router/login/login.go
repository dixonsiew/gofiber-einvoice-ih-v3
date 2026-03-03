package login

import (
    "einvoiceih/controller/login"
    "github.com/gofiber/fiber/v3"
)

func SetupRoutes(router fiber.Router) {
    inv := router.Group("/login")
    inv.Get("/token", login.LoginApi)
    inv.Get("/tokenDoc", login.LoginDocApi)
}