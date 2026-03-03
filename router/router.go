package router

import (
    "einvoiceih/router/common"
    "einvoiceih/router/invoice"
    "einvoiceih/router/login"
    "fmt"

    "github.com/gofiber/fiber/v3"
    "github.com/gofiber/fiber/v3/middleware/logger"
)

func SetupRoutes(app *fiber.App, basePath string) {
    api := app.Group(fmt.Sprintf("/%s", basePath), logger.New())
    common.SetupRoutes(api)
    login.SetupRoutes(api)
    invoice.SetupRoutes(api)
}
