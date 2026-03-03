package invoice

import (
    "einvoiceih/controller/invoice"

    "github.com/gofiber/fiber/v3"
)

func SetupRoutes(router fiber.Router) {
    inv := router.Group("/invoice")
    inv.Get("/csv", invoice.GetInvoiceCsv)
    inv.Get("/pending/upload", invoice.GetInvoicePendingUpload)
    inv.Get("/upload", invoice.GetInvoiceUpload)
    inv.Get("/ihpinvoicesummary", invoice.GetInvoiceSummary)
    inv.Get("/ihpinvoicedetails", invoice.GetInvoiceDetails)
    inv.Get("/ihpinvoicerejection", invoice.GetInvoiceRejection)
    inv.Get("/ihpinvoiceversion", invoice.GetInvoiceVersion)
    inv.Get("/csv/rejection", invoice.GetInvoiceCsvRejection)
    inv.Get("/csv/summary", invoice.GetInvoiceCsvSummary)
    inv.Get("/csv/details", invoice.GetInvoiceCsvDetails)
    inv.Get("/csv/e400", invoice.GetInvoiceCsvE400)
    inv.Get("/csv/x72", invoice.GetInvoiceCsvX72)
    inv.Get("/csv/72hr", invoice.GetInvoiceCsv72 )
    inv.Get("/submit/doc/qr/:invoiceinvoiceNumber", invoice.GetInvoiceSubmittedDocQr)
}
