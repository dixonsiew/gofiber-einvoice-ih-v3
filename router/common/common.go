package common

import (
    "einvoiceih/controller/common"
    "github.com/gofiber/fiber/v3"
)

func SetupRoutes(router fiber.Router) {
    inv := router.Group("/common")
    inv.Get("/taxpayersearchtin", common.GetTaxPayerTin)
    inv.Get("/upload", common.TestUpload)
    inv.Get("/cron/start", common.StartCron)
    inv.Get("/cron/stop", common.StopCron)
    inv.Get("/cron/stat", common.CronStat)
    inv.Get("/ssh/ihp", common.TestSSH)
    inv.Get("/ssh/doc", common.TestSSHDoc)
    inv.Get("/test/mail", common.TestMail)
    inv.Get("/test/ntfy", common.TestNtfy)
}
