package invoice

import (
    "bufio"
    "context"
    "einvoiceih/dbmodel"
    srv "einvoiceih/service"
    "einvoiceih/utils"
    "encoding/json"
    "fmt"
    "os"
    "strings"
    "time"

    "github.com/gofiber/fiber/v3"
    "github.com/pkg/sftp"
)

// GetInvoiceCsv
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/csv [get]
func GetInvoiceCsv(c fiber.Ctx) error {
    o, err := srv.GetInvoiceEvent()
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    seqno := o.EVENT_SEQ_NO.String
    fname := o.IH_MIDDLEWARE_FILENAME.String
    invtype := o.EINVOICE_TYPE_CODE.String
    invcode := o.EINVOICE_CODE.String
    invport := o.INVOICE_PORTION.String
    fname = fmt.Sprintf("%s.csv", fname)

    if seqno == "" {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    ls, err := srv.GetInvoiceMiddlewareBySeqNo(seqno)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    var x dbmodel.INTF_INT_EINVOICE_IH_MIDDLEWARE
    tin := ""
    // statusCode := fiber.StatusOK
    // var md fiber.Map

    if len(ls) > 0 {
        x = ls[0]
        if x.BUYER_TIN_DATA == "" {
            _, _ = srv.GetBuyerTin(c, &x)
            tin = x.BUYER_TIN_DATA
        } else {
            tin = x.BUYER_TIN_DATA
        }
    }

    if tin == "" {
        tin = "EI00000000010"
        x.BUYER_TIN_DATA = tin
    }

    /* if tin == "" {
        ex := "No TIN found for the provided search criteria. Please refine your search."
        if statusCode != fiber.StatusOK {
            if md["message"] != nil {
                ex = md["message"].(string)
            }
        } else {
            statusCode = fiber.StatusNotFound
        }

        srv.UpdateInvoiceEventRejected(seqno, fmt.Sprintf("%d - %s", statusCode, ex), nil)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "status": 0,
            "error": ex,
        })
    } */

    var file2 *os.File
    if invport != "doctor" {
        file2, err = os.Create(fmt.Sprintf(`%s\%s`, utils.Setting.CSVPATH, fname))
        if err != nil {
            utils.LogError(err)
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "err": err.Error(),
            })
        }
    } else {
        file2, err = os.Create(fmt.Sprintf(`%s\%s`, utils.Setting.CSVDOCPATH, fname))
        if err != nil {
            utils.LogError(err)
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "err": err.Error(),
            })
        }
    }

    defer file2.Close()

    bufioWriter := bufio.NewWriter(file2)

    header := dbmodel.GetCsvHeader(invtype)
    hs := strings.Join(header, ",")
    bufioWriter.WriteString(hs)
    bufioWriter.WriteString("\r\n")

    for i, o := range ls {
        s := o.GetCsv(tin, i == 0)
        v := strings.Join(s, ",")
        bufioWriter.WriteString(v)
        bufioWriter.WriteString("\r\n")
    }

    bufioWriter.Flush()

    srv.InvoiceCsvGenerated(seqno, invcode, invtype, invport, fname)
    //srv.InsertSubmittedDoc(seqno, invcode)

    return c.JSON(fiber.Map{
        "status": 1,
        "file":   fname,
    })
}

// GetInvoicePendingUpload
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/pending/upload [get]
func GetInvoicePendingUpload(c fiber.Ctx) error {
    o, err := srv.GetInvoiceCsvPendingUpload()
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "count": 0,
        })
    }

    go utils.SendNtfyPendingUpload(o)
    go utils.SendMailPendingUpload(o)
    return c.JSON(fiber.Map{
        "count": o,
    })
}

// GetInvoiceUpload
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/upload [get]
func GetInvoiceUpload(c fiber.Ctx) error {
    defer utils.CatchPanic("GetInvoiceUpload")
    fname, portion, err := srv.GetInvoiceCsvFile()
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if fname == "" {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    isDoc := portion == "doctor"
    var client *sftp.Client
    if isDoc == false {
        if utils.SftpIHP.Client == nil {
            utils.SftpIHP.ReConnect()
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "status": 0,
            })
        }

        client = utils.SftpIHP.Client
    } else {
        if utils.SftpDoc.Client == nil {
            utils.SftpDoc.ReConnect()
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "status": 0,
            })
        }

        client = utils.SftpDoc.Client
    }

    fsrc, err := utils.UploadToFtp(fname, isDoc, client)

    if err != nil {
        if isDoc == false {
            utils.SftpIHP.ReConnect()
        } else {
            utils.SftpDoc.ReConnect()
        }
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if utils.Setting.UCSVPATH == "" {
        err = os.Remove(fsrc)
        if err != nil {
            utils.LogError(err)
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "err": err.Error(),
            })
        }
    } else {
        newPath := fmt.Sprintf(`%s\%s`, utils.Setting.UCSVPATH, fname)
        err = os.Rename(fsrc, newPath)
        if err != nil {
            utils.LogError(err)
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                "err": err.Error(),
            })
        }
    }

    srv.UpdateInvoiceCsvUploaded(fname)

    return c.JSON(fiber.Map{
        "status": 1,
    })
}

// GetInvoiceSummary
//
// @Tags Invoice
// @Produce json
// @Param InvoiceTypeCode query string true  "InvoiceTypeCode" default(01)
// @Description InvoiceTypeCode
// @Description  01 – Invoice
// @Description  02 – Credit Note
// @Description  03 – Debit Note
// @Description  04 – Refund note
// @Description  11 – selfbilled invoice
// @Description  12 – selfbilled credit note
// @Description  13 – selfbilled debit note
// @Description  14 – selfbilled refund note
// @Param SourceInvoiceNumber query string true "The original invoice number assigned by the source"
// @Param InvoiceNumber query string false "Unique identifier assigned to each invoice"
// @Param InvoiceDateLocal query string false "The invoice date in the format dd/mm/yyyy"
// @Success 200
// @Router /invoice/ihpinvoicesummary [get]
func GetInvoiceSummary(c fiber.Ctx) error {
    q := c.Query("portion")
    isDoc := false
    px := "IHP/IHPInvoiceSummary"
    if q == "doctor" {
        isDoc = true
        px = "IHH/IHHInvoiceSummary"
    }
    url := fmt.Sprintf("%s/Integration/api/%s/%s", utils.Setting.API_BASE_URL, utils.Setting.V, px)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, utils.GetAuthHeader(isDoc)).
        SetQueryParam("InvoiceTypeCode", c.Query("InvoiceTypeCode")).
        SetQueryParam("SourceInvoiceNumber", c.Query("SourceInvoiceNumber")).
        SetQueryParam("InvoiceNumber", c.Query("InvoiceNumber")).
        SetQueryParam("InvoiceDateLocal", c.Query("InvoiceDateLocal")).
        Get(url)

    if err != nil {
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if res.StatusCode() == fiber.StatusUnauthorized {
        istatus := utils.Relogin(isDoc)
        if istatus != fiber.StatusOK {
            return c.Status(istatus).JSON(fiber.Map{
                "status": istatus,
            })
        }

        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "status": res.StatusCode(),
        })
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        s := res.String()
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err":  err.Error(),
            "body": s,
        })
    }

    return c.Status(res.StatusCode()).JSON(md)
}

// GetInvoiceDetails
//
// @Tags Invoice
// @Produce json
// @Param InvoiceTypeCode query string true  "InvoiceTypeCode" default(01)
// @Description InvoiceTypeCode
// @Description  01 – Invoice
// @Description  02 – Credit Note
// @Description  03 – Debit Note
// @Description  04 – Refund note
// @Description  11 – selfbilled invoice
// @Description  12 – selfbilled credit note
// @Description  13 – selfbilled debit note
// @Description  14 – selfbilled refund note
// @Param SourceInvoiceNumber query string true "The original invoice number assigned by the source"
// @Param InvoiceNumber query string true "Unique identifier assigned to each invoice"
// @Param InvoiceDateLocal query string false "The invoice date in the format dd/mm/yyyy"
// @Success 200
// @Router /invoice/ihpinvoicedetails [get]
func GetInvoiceDetails(c fiber.Ctx) error {
    q := c.Query("portion")
    isDoc := false
    px := "IHP/IHPInvoiceDetails"
    if q == "doctor" {
        isDoc = true
        px = "IHH/IHHInvoiceDetails"
    }
    url := fmt.Sprintf("%s/Integration/api/%s/%s", utils.Setting.API_BASE_URL, utils.Setting.V, px)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, utils.GetAuthHeader(isDoc)).
        SetQueryParam("InvoiceTypeCode", c.Query("InvoiceTypeCode")).
        SetQueryParam("SourceInvoiceNumber", c.Query("SourceInvoiceNumber")).
        SetQueryParam("InvoiceNumber", c.Query("InvoiceNumber")).
        SetQueryParam("InvoiceDateLocal", c.Query("InvoiceDateLocal")).
        Get(url)

    if err != nil {
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if res.StatusCode() == fiber.StatusUnauthorized {
        istatus := utils.Relogin(isDoc)
        if istatus != fiber.StatusOK {
            return c.Status(istatus).JSON(fiber.Map{
                "status": istatus,
            })
        }

        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "status": res.StatusCode(),
        })
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        s := res.String()
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err":  err.Error(),
            "body": s,
        })
    }

    return c.Status(res.StatusCode()).JSON(md)
}

// GetInvoiceRejection
//
// @Tags Invoice
// @Produce json
// @Param InvoiceTypeCode query string true  "InvoiceTypeCode" default(01)
// @Description InvoiceTypeCode
// @Description  01 – Invoice
// @Description  02 – Credit Note
// @Description  03 – Debit Note
// @Description  04 – Refund note
// @Description  11 – selfbilled invoice
// @Description  12 – selfbilled credit note
// @Description  13 – selfbilled debit note
// @Description  14 – selfbilled refund note
// @Param SourceInvoiceNumber query string true "The original invoice number assigned by the source"
// @Param InvoiceNumber query string false "Unique identifier assigned to each invoice"
// @Param InvoiceDateLocal query string false "The invoice date in the format dd/mm/yyyy"
// @Success 200
// @Router /invoice/ihpinvoicerejection [get]
func GetInvoiceRejection(c fiber.Ctx) error {
    q := c.Query("portion")
    isDoc := false
    px := "IHP/IHPInvoiceRejection"
    if q == "doctor" {
        isDoc = true
        px = "IHH/IHHInvoiceRejection"
    }
    url := fmt.Sprintf("%s/Integration/api/%s/%s", utils.Setting.API_BASE_URL, utils.Setting.V, px)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, utils.GetAuthHeader(isDoc)).
        SetQueryParam("InvoiceTypeCode", c.Query("InvoiceTypeCode")).
        SetQueryParam("SourceInvoiceNumber", c.Query("SourceInvoiceNumber")).
        SetQueryParam("InvoiceNumber", c.Query("InvoiceNumber")).
        SetQueryParam("InvoiceDateLocal", c.Query("InvoiceDateLocal")).
        Get(url)

    if err != nil {
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if res.StatusCode() == fiber.StatusUnauthorized {
        istatus := utils.Relogin(isDoc)
        if istatus != fiber.StatusOK {
            return c.Status(istatus).JSON(fiber.Map{
                "status": istatus,
            })
        }

        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "status": res.StatusCode(),
        })
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        s := res.String()
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err":  err.Error(),
            "body": s,
        })
    }

    if md["LHDN Rejected"] != nil {
        lr := md["LHDN Rejected"].([]any)
        if len(lr) > 0 {
            r := lr[0].(map[string]any)
            es := r["errorDetails"].(string)
            bx := []byte(es)
            if string(es[0]) == "[" {
                var lx []any
                err = json.Unmarshal(bx, &lx)
                if err != nil {
                    md["errorDetails"] = fiber.Map{
                        "errorHtml": es,
                    }
                    return c.Status(res.StatusCode()).JSON(md)
                }

                md["errorDetails"] = lx
            } else if string(es[0]) == "<" {
                md["errorDetails"] = fiber.Map{
                    "errorHtml": es,
                }
            } else {
                var me fiber.Map
                err = json.Unmarshal(bx, &me)
                if err != nil {
                    md["errorDetails"] = fiber.Map{
                        "errorHtml": es,
                    }
                    return c.Status(res.StatusCode()).JSON(md)
                }

                md["errorDetails"] = me
            }
        }
    }

    return c.Status(res.StatusCode()).JSON(md)
}

// GetInvoiceVersion
//
// @Tags Invoice
// @Produce json
// @Param InvoiceTypeCode query string true  "InvoiceTypeCode" default(01)
// @Description InvoiceTypeCode
// @Description  01 – Invoice
// @Description  02 – Credit Note
// @Description  03 – Debit Note
// @Description  04 – Refund note
// @Description  11 – selfbilled invoice
// @Description  12 – selfbilled credit note
// @Description  13 – selfbilled debit note
// @Description  14 – selfbilled refund note
// @Param SourceInvoiceNumber query string true "The original invoice number assigned by the source"
// @Param NewInvoiceNumber query string false "Unique identifier assigned to each invoice"
// @Param Version query string false "Version status"
// @Success 200
// @Router /invoice/ihpinvoiceversion [get]
func GetInvoiceVersion(c fiber.Ctx) error {
    q := c.Query("portion")
    isDoc := false
    px := "IHP/IHPInvoiceVersion"
    if q == "doctor" {
        isDoc = true
        px = "IHH/IHHInvoiceVersion"
    }
    url := fmt.Sprintf("%s/Integration/api/%s/%s", utils.Setting.API_BASE_URL, utils.Setting.V, px)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, utils.GetAuthHeader(isDoc)).
        SetQueryParam("InvoiceTypeCode", c.Query("InvoiceTypeCode")).
        SetQueryParam("SourceInvoiceNumber", c.Query("SourceInvoiceNumber")).
        SetQueryParam("NewInvoiceNumber", c.Query("NewInvoiceNumber")).
        SetQueryParam("Version", c.Query("Version")).
        Get(url)

    if err != nil {
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if res.StatusCode() == fiber.StatusUnauthorized {
        istatus := utils.Relogin(isDoc)
        if istatus != fiber.StatusOK {
            return c.Status(istatus).JSON(fiber.Map{
                "status": istatus,
            })
        }

        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "status": res.StatusCode(),
        })
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        s := res.String()
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err":  err,
            "body": s,
        })
    }

    return c.Status(res.StatusCode()).JSON(md)
}

// GetInvoiceCsvDetails
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/csv/details [get]
func GetInvoiceCsvDetails(c fiber.Ctx) error {
    o, _ := srv.GetInvoiceSubmittedDoc()
    ev, _ := srv.GetInvoiceEventBySeqNo(o.EVENT_SEQ_NO.String)
    if o.DOCUMENT_UUID.String == "" {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    invTypeCode := ev.EINVOICE_TYPE_CODE.String
    url := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/ihpinvoicedetails", utils.Setting.PORT)
    ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetQueryParam("InvoiceTypeCode", invTypeCode).
        SetQueryParam("SourceInvoiceNumber", o.EINVOICE_CODE.String).
        SetQueryParam("InvoiceNumber", o.SUBMISSION_INVOICE_CODE_NO.String).
        SetQueryParam("portion", ev.INVOICE_PORTION.String).
        Get(url)
    fmt.Printf("\nihpinvoicedetails InvoiceTypeCode=%s&SourceInvoiceNumber=%s&InvoiceNumber=%s\n", invTypeCode, o.EINVOICE_CODE.String, o.SUBMISSION_INVOICE_CODE_NO.String)

    if err != nil {
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        s := res.String()
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err":  err.Error(),
            "body": s,
        })
    }

    if res.StatusCode() != fiber.StatusOK {
        srv.InvoiceDetailsError(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, o.SUBMISSION_INVOICE_CODE_NO.String, md)
        return c.Status(res.StatusCode()).JSON(md)
    }

    srv.InvoiceDetails(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, o.SUBMISSION_INVOICE_CODE_NO.String, md)
    return c.JSON(fiber.Map{
        "status": res.StatusCode(),
    })
}

// GetInvoiceCsvSummary
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/csv/summary [get]
func GetInvoiceCsvSummary(c fiber.Ctx) error {
    o, _ := srv.GetInvoiceCsvValidated()
    if o.EVENT_SEQ_NO.String == "" {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    url := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/ihpinvoicesummary", utils.Setting.PORT)
    ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetQueryParam("InvoiceTypeCode", o.EINVOICE_TYPE_CODE.String).
        SetQueryParam("SourceInvoiceNumber", o.EINVOICE_CODE.String).
        SetQueryParam("portion", o.EINVOICE_PORTION.String).
        Get(url)
    fmt.Printf("\nihpinvoicesummary InvoiceTypeCode=%s&SourceInvoiceNumber=%s\n", o.EINVOICE_TYPE_CODE.String, o.EINVOICE_CODE.String)

    if err != nil {
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    if res.StatusCode() == fiber.StatusBadRequest {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "status": res.StatusCode(),
        })
    }

    if res.StatusCode() == 500 {
        s := res.String()
        utils.LogInfo(s)
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        s := res.String()
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err":  err.Error(),
            "body": s,
        })
    }

    if res.StatusCode() != fiber.StatusOK {
        return c.Status(res.StatusCode()).JSON(md)
    }

    srv.InvoiceSummary(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, md)
    return c.JSON(fiber.Map{
        "status": res.StatusCode(),
    })
}

// GetInvoiceCsvE400
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/csv/e400 [get]
func GetInvoiceCsvE400(c fiber.Ctx) error {
    o, _ := srv.GetInvoiceCsv400()
    if o.EVENT_SEQ_NO.String == "" {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    invStatus, statusCode, mx := utils.GetInvoiceStatus(o.EINVOICE_TYPE_CODE.String, o.EINVOICE_CODE.String, o.CSV_FILENAME.String, o.EINVOICE_PORTION.String)
    if statusCode == fiber.StatusServiceUnavailable {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if statusCode == fiber.StatusBadRequest {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if invStatus == "" {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if statusCode == fiber.StatusOK {
        if invStatus != "IRBResponseSuccess" && invStatus != "IRBResponseFailed" && invStatus != "InputDataError" && invStatus != "Duplicate Invoice Number" {
            srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
            return c.Status(statusCode).JSON(mx)
        }

        if invStatus == "IRBResponseSuccess" {
            srv.UpdateInvoiceCsvSuccess(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String)
            return c.Status(statusCode).JSON(mx)
        }

        if invStatus == "Duplicate Invoice Number" {
            ms := fmt.Sprintf("InvoiceVersion: %s", invStatus)
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
            return c.Status(statusCode).JSON(mx)
        }
    } else {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    statusCode, md := utils.GetInvoiceRejection(o.EINVOICE_TYPE_CODE.String, o.EINVOICE_CODE.String, o.EINVOICE_PORTION.String)
    if statusCode == fiber.StatusServiceUnavailable {
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusBadRequest {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusNotFound {
        // srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        // return c.Status(statusCode).JSON(md)
        srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, "InvoiceRejection: 404 - No invoice rejections found.", nil)
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == 500 {
        ms, b := md["message"].(string)
        if b {
            ms = fmt.Sprintf("InvoiceRejection: %s", ms)
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
        } else {
            ms = "InvoiceRejection: API Internal Server Error"
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
        }

        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusOK {
        le, b := md["ETL Failed"].([]any)
        ms := ""
        if md["errorDetails"] != nil {
            ms = utils.GetLHDNErrors(md)
        } else if b && len(le) > 0 {
            ms = utils.GetETLErrors(le)
        }

        ms = fmt.Sprintf("InvoiceRejection: %s", ms)
        srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
    }

    return c.JSON(fiber.Map{
        "status": statusCode,
    })
}

// GetInvoiceCsvX72
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/csv/x72 [get]
func GetInvoiceCsvX72(c fiber.Ctx) error {
    o, _ := srv.GetInvoiceCsv72()
    if o.EVENT_SEQ_NO.String == "" {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    invStatus, statusCode, mx := utils.GetInvoiceStatus(o.EINVOICE_TYPE_CODE.String, o.EINVOICE_CODE.String, o.CSV_FILENAME.String, o.EINVOICE_PORTION.String)
    if statusCode == fiber.StatusServiceUnavailable {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if statusCode == fiber.StatusBadRequest {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if invStatus == "" {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if statusCode == fiber.StatusOK {
        if invStatus != "IRBResponseSuccess" && invStatus != "IRBResponseFailed" && invStatus != "InputDataError" && invStatus != "Duplicate Invoice Number" {
            srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
            return c.Status(statusCode).JSON(mx)
        }

        if invStatus == "IRBResponseSuccess" {
            srv.UpdateInvoiceCsvSuccess(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String)
            return c.Status(statusCode).JSON(mx)
        }

        if invStatus == "Duplicate Invoice Number" {
            ms := fmt.Sprintf("InvoiceVersion: %s", invStatus)
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
            return c.Status(statusCode).JSON(mx)
        }
    } else {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    statusCode, md := utils.GetInvoiceRejection(o.EINVOICE_TYPE_CODE.String, o.EINVOICE_CODE.String, o.EINVOICE_PORTION.String)
    if statusCode == fiber.StatusServiceUnavailable {
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusBadRequest {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusNotFound {
        // srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        // return c.Status(statusCode).JSON(md)
        srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, "InvoiceRejection: 404 - No invoice rejections found.", nil)
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == 500 {
        ms, b := md["message"].(string)
        if b {
            ms = fmt.Sprintf("InvoiceRejection: %s", ms)
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
        } else {
            ms = "InvoiceRejection: API Internal Server Error"
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
        }

        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusOK {
        le, b := md["ETL Failed"].([]any)
        ms := ""
        if md["errorDetails"] != nil {
            ms = utils.GetLHDNErrors(md)
        } else if b && len(le) > 0 {
            ms = utils.GetETLErrors(le)
        }

        ms = fmt.Sprintf("InvoiceRejection: %s", ms)
        srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
    }

    return c.JSON(fiber.Map{
        "status": statusCode,
    })
}

// GetInvoiceCsvRejection
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/csv/rejection [get]
func GetInvoiceCsvRejection(c fiber.Ctx) error {
    o, _ := srv.GetInvoiceCsvUploaded()
    if o.EVENT_SEQ_NO.String == "" {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    invStatus, statusCode, mx := utils.GetInvoiceStatus(o.EINVOICE_TYPE_CODE.String, o.EINVOICE_CODE.String, o.CSV_FILENAME.String, o.EINVOICE_PORTION.String)
    if statusCode == fiber.StatusServiceUnavailable {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if statusCode == fiber.StatusBadRequest {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if invStatus == "" {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    if statusCode == fiber.StatusOK {
        if invStatus != "IRBResponseSuccess" && invStatus != "IRBResponseFailed" && invStatus != "InputDataError" && invStatus != "Duplicate Invoice Number" {
            srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
            return c.Status(statusCode).JSON(mx)
        }

        if invStatus == "IRBResponseSuccess" {
            srv.UpdateInvoiceCsvSuccess(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String)
            return c.Status(statusCode).JSON(mx)
        }

        if invStatus == "Duplicate Invoice Number" {
            ms := fmt.Sprintf("InvoiceVersion: %s", invStatus)
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
            return c.Status(statusCode).JSON(mx)
        }
    } else {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(mx)
    }

    statusCode, md := utils.GetInvoiceRejection(o.EINVOICE_TYPE_CODE.String, o.EINVOICE_CODE.String, o.EINVOICE_PORTION.String)
    if statusCode == fiber.StatusServiceUnavailable {
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusBadRequest {
        srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusNotFound {
        // srv.UpdateInvoiceCsv400(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, nil)
        // return c.Status(statusCode).JSON(md)
        srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, "InvoiceRejection: 404 - No invoice rejections found.", nil)
        return c.Status(statusCode).JSON(md)
    }

    if statusCode == 500 {
        ms, b := md["message"].(string)
        if b {
            ms = fmt.Sprintf("InvoiceRejection: %s", ms)
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
        } else {
            ms = "InvoiceRejection: API Internal Server Error"
            srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
        }

        return c.Status(statusCode).JSON(md)
    }

    if statusCode == fiber.StatusOK {
        le, b := md["ETL Failed"].([]any)
        ms := ""
        if md["errorDetails"] != nil {
            ms = utils.GetLHDNErrors(md)
        } else if b && len(le) > 0 {
            ms = utils.GetETLErrors(le)
        }

        ms = fmt.Sprintf("InvoiceRejection: %s", ms)
        srv.UpdateInvoiceCsvRejected(o.EVENT_SEQ_NO.String, o.EINVOICE_CODE.String, ms, nil)
    }

    return c.JSON(fiber.Map{
        "status": statusCode,
    })
}

// GetInvoiceCsv72
//
// @Tags Invoice
// @Produce json
// @Success 200
// @Router /invoice/csv/72hr [get]
func GetInvoiceCsv72(c fiber.Ctx) error {
    go func() {
        srv.UpdateInvoiceCsvSuspended()
    }()
    return c.JSON(fiber.Map{
        "status": fiber.StatusOK,
    })
}

// GetInvoiceSubmittedDocQr
//
// @Tags Invoice
// @Produce json
// @Param        invoiceNumber   path      string  true  "Unique identifier assigned to each invoice"
// @Success 200
// @Router /invoice/submit/doc/qr/{invoiceNumber} [get]
func GetInvoiceSubmittedDocQr(c fiber.Ctx) error {
    uuid := c.Params("invoiceNumber")
    data, err := srv.GetInvoiceSubmittedDocQr(uuid)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err,
        })
    } else {
        if data == nil {
            return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
                "error": "notFound",
            })
        }
    }

    c.Set(fiber.HeaderContentType, "image/png")
    return c.Send(data)
}
