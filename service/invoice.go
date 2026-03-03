package service

import (
    "database/sql"
    "einvoiceih/database"
    "einvoiceih/dbmodel"
    "einvoiceih/utils"
    "fmt"
    "slices"
    "strconv"
    "time"

    "github.com/gofiber/fiber/v3"
)

func GetBuyerTin(c fiber.Ctx, ih *dbmodel.INTF_INT_EINVOICE_IH_MIDDLEWARE) (int, fiber.Map) {
    tin := ""
    schemes := []string{"NRIC", "BRN", "ARMY"}
    statusCode := fiber.StatusOK
    var md fiber.Map

    if slices.Contains(schemes, ih.BUYER_TIN_SCHEME_ID.String) {
        tin = GetTin(ih.BUYER_REG_ID.String)
        if tin == "" {
            tin, statusCode, md = utils.GetBuyerTin(ih.BUYER_REG_ID.String, ih.BUYER_TIN_SCHEME_ID.String, c)
            if tin != "" {
                ih.BUYER_TIN_DATA = tin
                InsertTin(tin, ih.BUYER_REG_ID.String)
            } else {
                if statusCode != fiber.StatusOK {
                    retry := 3
                    for range retry {
                        time.Sleep(200 * time.Millisecond)
                        tin, statusCode, md = utils.GetBuyerTin(ih.BUYER_REG_ID.String, ih.BUYER_TIN_SCHEME_ID.String, c)
                        if tin != "" {
                            ih.BUYER_TIN_DATA = tin
                            InsertTin(tin, ih.BUYER_REG_ID.String)
                            break
                        }
                    }
                }
            }
        } else {
            ih.BUYER_TIN_DATA = tin
        }
    }

    return statusCode, md
}

func InsertTin(tin string, nric string) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `INSERT INTO INTF_INT_EINVOICE_NRIC_MAPPING (NRIC, TIN) VALUES(:1, :2)`
    _, err := db.Exec(q, nric, tin)
    if err != nil {
        utils.LogError(err)
    }
}

func GetTin(nric string) string {
    tin := ""
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return tin
    }

    q := `SELECT TIN FROM INTF_INT_EINVOICE_NRIC_MAPPING WHERE NRIC = :nric FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, nric)
    if err != nil {
        utils.LogError(err)
        return tin
    }

    defer rows.Close()

    var TIN sql.NullString

    if rows.Next() {
        err := rows.Scan(&TIN)

        if err != nil {
            utils.LogError(err)
            return tin
        }

        tin = TIN.String
    }

    return tin
}

func GetInvoiceEventBySeqNo(eventSeqNo string) (dbmodel.INTF_INT_EINVOICE_EVENTS, error) {
    var o dbmodel.INTF_INT_EINVOICE_EVENTS
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, IH_MIDDLEWARE_FILENAME, EINVOICE_TYPE_CODE, EINVOICE_CODE, INVOICE_PORTION FROM INTF_INT_EINVOICE_EVENTS 
        WHERE EVENT_SEQ_NO = :eventSeqNo 
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, eventSeqNo)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    if rows.Next() {
        err := rows.Scan(&o.EVENT_SEQ_NO, &o.IH_MIDDLEWARE_FILENAME, &o.EINVOICE_TYPE_CODE, &o.EINVOICE_CODE, &o.INVOICE_PORTION)

        if err != nil {
            utils.LogError(err)
            return o, err
        }
    }

    return o, nil
}

func GetInvoiceEvent() (dbmodel.INTF_INT_EINVOICE_EVENTS, error) {
    var o dbmodel.INTF_INT_EINVOICE_EVENTS
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, IH_MIDDLEWARE_FILENAME, EINVOICE_TYPE_CODE, EINVOICE_CODE, INVOICE_PORTION
        FROM INTF_INT_EINVOICE_EVENTS
        WHERE PROCESSED_FLG = 'N' AND IH_MIDDLEWARE_FILENAME IS NOT NULL
        ORDER BY CREATION_DATE_TIME 
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    if rows.Next() {
        err := rows.Scan(&o.EVENT_SEQ_NO, &o.IH_MIDDLEWARE_FILENAME, &o.EINVOICE_TYPE_CODE, &o.EINVOICE_CODE, &o.INVOICE_PORTION)

        if err != nil {
            utils.LogError(err)
            return o, err
        }
    }

    return o, nil
}

func GetInvoiceMiddlewareBySeqNo(eventSeqNo string) ([]dbmodel.INTF_INT_EINVOICE_IH_MIDDLEWARE, error) {
    ls := make([]dbmodel.INTF_INT_EINVOICE_IH_MIDDLEWARE, 0)
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return ls, nil
    }

    q := `SELECT EVENT_SEQ_NO, EINVOICE_VERSION, EINVOICE_TYPE_CODE, EINVOICE_CODE, EINVOICE_DATE,
        CURRENCY_CODE, PAYMENT_MODE, SUPPLIER_BANK_ACC, SUPPLIER_NAME, SUPPLIER_TIN,
        SUPPLIER_TIN_SCHEME_ID, SUPPLIER_REG_ID, SUPPLIER_SST_REG_NO, SUPPLIER_TOURISM_TAX_REG_NO, SUPPLIER_EMAIL,
        SUPPLIER_MSIC_CODE, SUPPLIER_BIZ_ACTY_DESC, SUPPLIER_CONTACT_NO, SUPPLIER_ADDRESS_0, SUPPLIER_ADDRESS_1,
        SUPPLIER_ADDRESS_2, SUPPLIER_ADDRESS_POSTAL, SUPPLIER_ADDRESS_CITY, SUPPLIER_ADDRESS_STATE, SUPPLIER_ADDRESS_COUNTRY,
        BUYER_NAME, BUYER_TIN, BUYER_TIN_SCHEME_ID, BUYER_REG_ID, BUYER_SST_REG_NO,
        BUYER_EMAIL, BUYER_CONTACT_NO, BUYER_ADDRESS_0, BUYER_ADDRESS_1, BUYER_ADDRESS_2,
        BUYER_ADDRESS_POSTAL, BUYER_ADDRESS_CITY, BUYER_ADDRESS_STATE, BUYER_ADDRESS_COUNTRY, TOTAL_NET_AMT,
        SUM_OF_ALLOWANCES, TOTAL_EXCLUDING_TAX, TOTAL_TAX_AMT, TOTAL_INCLUDING_TAX, ROUNDING_AMT,
        TOTAL_PAYABLE_AMT, TOTAL_DISCOUNT_VALUE, TOTAL_NO_INV_LINES, TOTAL_TAXABLE_AMT_PER_TAX_TYPE, TAX_TYPE,
        BILL_DETAILS_SEQ_NO, ITEM_CLASSIFICATION_CODE, ITEM_CLASSIFICATION_CLASS, ITEM_DESC, ITEM_UNIT_PRICE,
        ITEM_QUANTITY, ITEM_SUBTOTAL, ITEM_TAX_AMT, ITEM_TOTAL_EXCLUDING_TAX, ITEM_NETT_AMT,
        ITEM_DISCOUNT_AMT, INVOICE_LINE_NET_AMT, IHP_FACILITY_CODE, IHP_DOCTOR_CODE, PDF_DATE,
        PDF_DESC, PDF_UNIT, PDF_GROSS_CHARGES, PDF_DISCOUNT, PDF_TAX,
        PDF_PAYABLE, PDF_BILL_GROUP_DESC, PDF_PATIENT, PDF_ADDRESS, PDF_RN,
        PDF_BILLNO_INVNO, PDF_INVOICE_DATE, PDF_VISIT_NO, PDF_ADM_DATE, PDF_DISC_DATE,
        PDF_WARD_BED, PDF_LOS, PDF_CONSULTANT, PDF_TOTAL_BILL, RECORD_RUNNING_NO,
        PDF_CREDIT_NOTE, PDF_CREDIT_NOTE_DATE, PDF_ORIGINAL_INVOICE_NO, PDF_REASON, INV_DOC_REF, 
        INV_IRB_DOC_UUID, PDF_ORIGINAL_INVOICE_DATE, PDF_REMARKS, TAX_RATE, TOTAL_LINES_PER_TAX_CODE, 
        TAX_CATEGORY_RATE, INVOICE_TOTAL_TAX_AMT, TOTAL_TAX_TYPE
        FROM INTF_INT_EINVOICE_IH_MIDDLEWARE 
        WHERE EVENT_SEQ_NO = :eventSeqNo
        ORDER BY RECORD_RUNNING_NO ASC`
    rows, err := db.Query(q, eventSeqNo)
    if err != nil {
        utils.LogError(err)
        return ls, err
    }

    defer rows.Close()

    for rows.Next() {
        var o dbmodel.INTF_INT_EINVOICE_IH_MIDDLEWARE
        err := rows.Scan(&o.EVENT_SEQ_NO, &o.EINVOICE_VERSION, &o.EINVOICE_TYPE_CODE, &o.EINVOICE_CODE, &o.EINVOICE_DATE,
            &o.CURRENCY_CODE, &o.PAYMENT_MODE, &o.SUPPLIER_BANK_ACC, &o.SUPPLIER_NAME, &o.SUPPLIER_TIN,
            &o.SUPPLIER_TIN_SCHEME_ID, &o.SUPPLIER_REG_ID, &o.SUPPLIER_SST_REG_NO, &o.SUPPLIER_TOURISM_TAX_REG_NO, &o.SUPPLIER_EMAIL,
            &o.SUPPLIER_MSIC_CODE, &o.SUPPLIER_BIZ_ACTY_DESC, &o.SUPPLIER_CONTACT_NO, &o.SUPPLIER_ADDRESS_0, &o.SUPPLIER_ADDRESS_1,
            &o.SUPPLIER_ADDRESS_2, &o.SUPPLIER_ADDRESS_POSTAL, &o.SUPPLIER_ADDRESS_CITY, &o.SUPPLIER_ADDRESS_STATE, &o.SUPPLIER_ADDRESS_COUNTRY,
            &o.BUYER_NAME, &o.BUYER_TIN, &o.BUYER_TIN_SCHEME_ID, &o.BUYER_REG_ID, &o.BUYER_SST_REG_NO,
            &o.BUYER_EMAIL, &o.BUYER_CONTACT_NO, &o.BUYER_ADDRESS_0, &o.BUYER_ADDRESS_1, &o.BUYER_ADDRESS_2,
            &o.BUYER_ADDRESS_POSTAL, &o.BUYER_ADDRESS_CITY, &o.BUYER_ADDRESS_STATE, &o.BUYER_ADDRESS_COUNTRY, &o.TOTAL_NET_AMT,
            &o.SUM_OF_ALLOWANCES, &o.TOTAL_EXCLUDING_TAX, &o.TOTAL_TAX_AMT, &o.TOTAL_INCLUDING_TAX, &o.ROUNDING_AMT,
            &o.TOTAL_PAYABLE_AMT, &o.TOTAL_DISCOUNT_VALUE, &o.TOTAL_NO_INV_LINES, &o.TOTAL_TAXABLE_AMT_PER_TAX_TYPE, &o.TAX_TYPE,
            &o.BILL_DETAILS_SEQ_NO, &o.ITEM_CLASSIFICATION_CODE, &o.ITEM_CLASSIFICATION_CLASS, &o.ITEM_DESC, &o.ITEM_UNIT_PRICE,
            &o.ITEM_QUANTITY, &o.ITEM_SUBTOTAL, &o.ITEM_TAX_AMT, &o.ITEM_TOTAL_EXCLUDING_TAX, &o.ITEM_NETT_AMT,
            &o.ITEM_DISCOUNT_AMT, &o.INVOICE_LINE_NET_AMT, &o.IHP_FACILITY_CODE, &o.IHP_DOCTOR_CODE, &o.PDF_DATE,
            &o.PDF_DESC, &o.PDF_UNIT, &o.PDF_GROSS_CHARGES, &o.PDF_DISCOUNT, &o.PDF_TAX,
            &o.PDF_PAYABLE, &o.PDF_BILL_GROUP_DESC, &o.PDF_PATIENT, &o.PDF_ADDRESS, &o.PDF_RN,
            &o.PDF_BILLNO_INVNO, &o.PDF_INVOICE_DATE, &o.PDF_VISIT_NO, &o.PDF_ADM_DATE, &o.PDF_DISC_DATE,
            &o.PDF_WARD_BED, &o.PDF_LOS, &o.PDF_CONSULTANT, &o.PDF_TOTAL_BILL, &o.RECORD_RUNNING_NO,
            &o.PDF_CREDIT_NOTE, &o.PDF_CREDIT_NOTE_DATE, &o.PDF_ORIGINAL_INVOICE_NO, &o.PDF_REASON, &o.INV_DOC_REF,
            &o.INV_IRB_DOC_UUID, &o.PDF_ORIGINAL_INVOICE_DATE, &o.PDF_REMARKS, &o.TAX_RATE, &o.TOTAL_LINES_PER_TAX_CODE,
            &o.TAX_CATEGORY_RATE, &o.INVOICE_TOTAL_TAX_AMT, &o.TOTAL_TAX_TYPE,
        )

        if err != nil {
            utils.LogError(err)
            continue
        }

        o.BUYER_TIN_DATA = o.BUYER_TIN.String
        ls = append(ls, o)
    }

    return ls, nil
}

func GetInvoiceCsvFile() (string, string, error) {
    var o dbmodel.EINVOICE_SUBMITTED_CSV
    fn := ""
    portion := ""

    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return fn,portion, nil
    }

    q := `SELECT CSV_FILENAME, EINVOICE_PORTION FROM EINVOICE_SUBMITTED_CSV 
        WHERE PROCESSED_FLG = 'G' 
        ORDER BY REC_CREATE_DATETIME 
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return fn, portion, err
    }

    defer rows.Close()

    if rows.Next() {
        err := rows.Scan(&o.CSV_FILENAME, &o.EINVOICE_PORTION)

        if err != nil {
            utils.LogError(err)
            return fn, portion, err
        }

        fn = o.CSV_FILENAME.String
        portion = o.EINVOICE_PORTION.String
    }

    return fn, portion, nil
}

func UpdateInvoiceEvent(eventSeqNo string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE INTF_INT_EINVOICE_EVENTS SET PROCESSED_FLG = 'Y', ERROR_MESSAGE = NULL, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(eventSeqNo)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        _, err := db.Exec(q, eventSeqNo)
        if err != nil {
            utils.LogError(err)
        }
    }
}

func UpdateIHMiddleware(eventSeqNo string, einvoiceCode string, einvoiceNumber string, billDetailsSeqNo int, uuid string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE INTF_INT_EINVOICE_IH_MIDDLEWARE SET SUBMMITTED_DOC_UUID = :uuid, INV_IRB_DOC_UUID = :uuid, INV_DOC_REF = :einvoiceNumber
        WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode AND BILL_DETAILS_SEQ_NO = :billDetailsSeqNo`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(uuid, uuid, einvoiceNumber, eventSeqNo, einvoiceCode, billDetailsSeqNo)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        _, err := db.Exec(q, uuid, uuid, einvoiceNumber, eventSeqNo, einvoiceCode, billDetailsSeqNo)
        if err != nil {
            utils.LogError(err)
        }
    }
}

func UpdateInvoiceEventRejected(eventSeqNo string, errms string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE INTF_INT_EINVOICE_EVENTS SET PROCESSED_FLG = 'Y', ERROR_MESSAGE = :errms, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(errms, eventSeqNo)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        _, err := db.Exec(q, errms, eventSeqNo)
        if err != nil {
            utils.LogError(err)
        }
    }
}

func GetInvoiceCsvValidated() (dbmodel.EINVOICE_SUBMITTED_CSV, error) {
    var o dbmodel.EINVOICE_SUBMITTED_CSV
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, EINVOICE_CODE, EINVOICE_TYPE_CODE, EINVOICE_PORTION, CSV_FILENAME
        FROM EINVOICE_SUBMITTED_CSV 
        WHERE PROCESSED_FLG = 'S'
        ORDER BY CSV_GENERATION_DATETIME
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    if rows.Next() {
        err := rows.Scan(&o.EVENT_SEQ_NO, &o.EINVOICE_CODE, &o.EINVOICE_TYPE_CODE, &o.EINVOICE_PORTION, &o.CSV_FILENAME)

        if err != nil {
            utils.LogError(err)
            return o, err
        }
    }

    return o, nil
}

func GetInvoiceCsv400() (dbmodel.EINVOICE_SUBMITTED_CSV, error) {
    var o dbmodel.EINVOICE_SUBMITTED_CSV
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, EINVOICE_CODE, EINVOICE_TYPE_CODE, EINVOICE_PORTION, CSV_FILENAME
        FROM EINVOICE_SUBMITTED_CSV 
        WHERE PROCESSED_FLG = 'E' AND PROCESS_DATE_TIME < SYSDATE - INTERVAL '30' MINUTE 
        ORDER BY PROCESS_DATE_TIME
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    if rows.Next() {
        err := rows.Scan(&o.EVENT_SEQ_NO, &o.EINVOICE_CODE, &o.EINVOICE_TYPE_CODE, &o.EINVOICE_PORTION, &o.CSV_FILENAME)

        if err != nil {
            utils.LogError(err)
            return o, err
        }
    }

    return o, nil
}

func GetInvoiceCsv72() (dbmodel.EINVOICE_SUBMITTED_CSV, error) {
    var o dbmodel.EINVOICE_SUBMITTED_CSV
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, EINVOICE_CODE, EINVOICE_TYPE_CODE, EINVOICE_PORTION, CSV_FILENAME
        FROM EINVOICE_SUBMITTED_CSV 
        WHERE PROCESSED_FLG = 'X' 
        ORDER BY PROCESS_DATE_TIME DESC
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    if rows.Next() {
        err := rows.Scan(&o.EVENT_SEQ_NO, &o.EINVOICE_CODE, &o.EINVOICE_TYPE_CODE, &o.EINVOICE_PORTION, &o.CSV_FILENAME)

        if err != nil {
            utils.LogError(err)
            return o, err
        }
    }

    return o, nil
}

func GetInvoiceCsvPendingUpload() (int, error) {
    var n int = 0
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return n, nil
    }

    q := `SELECT COUNT(EVENT_SEQ_NO) FROM EINVOICE_SUBMITTED_CSV WHERE PROCESSED_FLG = 'G'`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return n, err
    }

    defer rows.Close()

    if rows.Next() {
        var i sql.NullInt32
        err := rows.Scan(&i)

        if err != nil {
            utils.LogError(err)
            return n, err
        }
        if i.Valid {
           n = int(i.Int32) 
        }
    }

    return n, nil
}

func GetInvoiceCsvUploaded() (dbmodel.EINVOICE_SUBMITTED_CSV, error) {
    var o dbmodel.EINVOICE_SUBMITTED_CSV
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, EINVOICE_CODE, EINVOICE_TYPE_CODE, EINVOICE_PORTION, CSV_FILENAME
        FROM EINVOICE_SUBMITTED_CSV 
        WHERE PROCESSED_FLG = 'N' AND CSV_GENERATION_DATETIME < SYSDATE - INTERVAL '2' HOUR 
        ORDER BY CSV_GENERATION_DATETIME
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    if rows.Next() {
        err := rows.Scan(&o.EVENT_SEQ_NO, &o.EINVOICE_CODE, &o.EINVOICE_TYPE_CODE, &o.EINVOICE_PORTION, &o.CSV_FILENAME)

        if err != nil {
            utils.LogError(err)
            return o, err
        }
    }

    return o, nil
}

func UpdateInvoiceCsv(eventSeqNo string, einvoiceCode string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_CSV SET PROCESSED_FLG = 'Y', CSV_SUBMISSION_MESSAGE = NULL, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(eventSeqNo, einvoiceCode)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        _, err := db.Exec(q, eventSeqNo, einvoiceCode)
        if err != nil {
            utils.LogError(err)
        }
    }
}

func UpdateInvoiceCsv400(eventSeqNo string, einvoiceCode string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_CSV SET PROCESSED_FLG = 'E', CSV_SUBMISSION_MESSAGE = NULL, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(eventSeqNo, einvoiceCode)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        _, err := db.Exec(q, eventSeqNo, einvoiceCode)
        if err != nil {
            utils.LogError(err)
        }
    }
}

func UpdateInvoiceCsvProc(eventSeqNo string, einvoiceCode string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_CSV SET PROCESSED_FLG = 'P', CSV_SUBMISSION_MESSAGE = NULL, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(eventSeqNo, einvoiceCode)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        _, err := db.Exec(q, eventSeqNo, einvoiceCode)
        if err != nil {
            utils.LogError(err)
        }
    }
}

func UpdateInvoiceCsvSuccess(eventSeqNo string, einvoiceCode string) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_CSV SET PROCESSED_FLG = 'S', CSV_SUBMISSION_MESSAGE = NULL, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode`
    _, err := db.Exec(q, eventSeqNo, einvoiceCode)
    if err != nil {
        utils.LogError(err)
    }
}

func UpdateInvoiceCsvRejected(eventSeqNo string, einvoiceCode string, ms string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_CSV SET PROCESSED_FLG = 'R', CSV_SUBMISSION_MESSAGE = :ms, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(ms, eventSeqNo, einvoiceCode)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        _, err := db.Exec(q, ms, eventSeqNo, einvoiceCode)
        if err != nil {
            utils.LogError(err)
        }
    }
}

func UpdateInvoiceCsvUploaded(fs string) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_CSV SET PROCESSED_FLG = 'N', CSV_GENERATION_DATETIME = CURRENT_TIMESTAMP, CSV_SUBMISSION_MESSAGE = NULL, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE CSV_FILENAME = :fs`
    _, err := db.Exec(q, fs)
    if err != nil {
        utils.LogError(err)
    }
}

func UpdateInvoiceCsvSuspended() {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    ms := "API call retry period expired"
    q := `UPDATE EINVOICE_SUBMITTED_CSV SET PROCESSED_FLG = 'X', CSV_SUBMISSION_MESSAGE = :ms, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE PROCESSED_FLG IN ('N', 'E') AND REC_CREATE_DATETIME <= TRUNC(SYSDATE) - 3`
    _, err := db.Exec(q, ms)
    if err != nil {
        utils.LogError(err)
    }
}

func InvoiceCsvGenerated(eventSeqNo string, einvoiceCode string, invTypeCode string, portion string, fs string) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    tx, err := db.Begin()
    if err != nil {
        utils.LogError(err)
        return
    }

    InsertSubmittedCsv(eventSeqNo, einvoiceCode, invTypeCode, portion, fs, tx)
    UpdateInvoiceEvent(eventSeqNo, tx)

    err = tx.Commit()
    if err != nil {
        utils.LogError(err)
    }
}

func InsertSubmittedCsv(eventSeqNo string, einvoiceCode string, invTypeCode string, portion string, fs string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

     q := `DELETE FROM EINVOICE_SUBMITTED_CSV WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode`
    _, err := db.Exec(q, eventSeqNo, einvoiceCode)
    if err != nil {
        utils.LogError(err)
    }

    q = `INSERT INTO EINVOICE_SUBMITTED_CSV
        (EVENT_SEQ_NO, EINVOICE_CODE, EINVOICE_TYPE_CODE, EINVOICE_PORTION, CSV_FILENAME, CSV_GENERATION_DATETIME, PROCESSED_FLG)
        VALUES(:eventSeqNo, :einvoiceCode, :invTypeCode, :portion, :fs, CURRENT_TIMESTAMP, 'G')`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(eventSeqNo, einvoiceCode, invTypeCode, portion, fs)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        _, err := db.Exec(q, eventSeqNo, einvoiceCode, invTypeCode, portion, fs)
        if err != nil {
            utils.LogError(err)
        }
    }
}

func InvoiceDetailsError(eventSeqNo string, einvoiceCode string, subInvoiceCode string, md fiber.Map) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    tx, err := db.Begin()
    if err != nil {
        utils.LogError(err)
        return
    }

    ms, b := md["message"].(string)
    if b {
        ms = fmt.Sprintf("InvoiceDetails: %s", ms)
        UpdateInvoiceCsvRejected(eventSeqNo, einvoiceCode, ms, tx)
        UpdateInvoiceSubmittedDocError(eventSeqNo, einvoiceCode, subInvoiceCode, tx)
    } else {
        ms = "InvoiceDetails: API Internal Server Error"
        UpdateInvoiceCsvRejected(eventSeqNo, einvoiceCode, ms, tx)
        UpdateInvoiceSubmittedDocError(eventSeqNo, einvoiceCode, subInvoiceCode, tx)
    }

    err = tx.Commit()
    if err != nil {
        utils.LogError(err)
    }
}

func InvoiceDetails(eventSeqNo string, einvoiceCode string, subInvoiceCode string, md fiber.Map) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    data, b := md["data"].([]any)
    if b == false {
        return
    }

    tx, err := db.Begin()
    if err != nil {
        utils.LogError(err)
        return
    }

    for _, x := range data {
        mx := x.(map[string]any)
        uuid := mx["IRBM Unique Identifier Number uuid"].(string)
        sourceInvoiceNumber := mx["Source Invoıce Number"].(string)
        einvoiceNumber := mx["e-Invoice Number"].(string)
        einvoiceTypeCode := mx["e-Invoice Type Code"].(string)
        InsertSubmittedDocDetail(mx, tx)
        if einvoiceTypeCode == "01" {
            lineItems := mx["eInvoice Line Items"].([]any)
            for _, it := range lineItems {
                mi := it.(map[string]any)
                flineId := mi["LineId"].(float64)
                lineId := int(flineId)
                UpdateIHMiddleware(eventSeqNo, sourceInvoiceNumber, einvoiceNumber, lineId, uuid, tx)
            }
        }
        
        UpdateInvoiceSubmittedDoc(uuid, tx)
    }

    UpdateInvoiceCsv(eventSeqNo, einvoiceCode, tx)

    err = tx.Commit()
    if err != nil {
        utils.LogError(err)
    }
}

func InvoiceSummary(eventSeqNo string, einvoiceCode string, md fiber.Map) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    data, b := md["data"].([]any)
    if b == false {
        return
    }

    tx, err := db.Begin()
    if err != nil {
        utils.LogError(err)
        return
    }

    for _, x := range data {
        mx := x.(map[string]any)
        InsertSubmittedDoc(eventSeqNo, einvoiceCode, mx, tx)
    }

    UpdateInvoiceCsvProc(eventSeqNo, einvoiceCode, tx)

    err = tx.Commit()
    if err != nil {
        utils.LogError(err)
    }
}

func InsertSubmittedDoc(eventSeqNo string, einvoiceCode string, md fiber.Map, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `DELETE FROM EINVOICE_SUBMITTED_DOC WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode`
    _, err := db.Exec(q, eventSeqNo, einvoiceCode)
    if err != nil {
        utils.LogError(err)
    }

    q = `INSERT INTO EINVOICE_SUBMITTED_DOC
        (SUBMISSION_DATETIME, SUBMISSION_HTTP_STATUS_CODE, SUBMISSION_STATUS, DOCUMENT_UUID, SUBMISSION_INVOICE_CODE_NO, EVENT_SEQ_NO, EINVOICE_CODE, PROCESSED_FLAG, VALIDATION_LINK_QR_BASE64)
        VALUES(CURRENT_TIMESTAMP, :httpStatus, :status, :uuid, :invoiceCodeNumber, :eventSeqNo, :einvoiceCode, 'N', :vlink)`
    stmt, err := tx.Prepare(q)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    defer stmt.Close()

    httpStatus := "200"
    status := "Valid"
    uuid := md["IRBM Unique Identifier Number uuid"].(string)
    sourceNumber := md["Source Number"].(string)
    invoiceCodeNumber := md["Invoice Number"].(string)
    valUrl := md["Validation Link"].(string)
    vlink, err := utils.GetQrBase64FromUrl(valUrl)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    _, err = stmt.Exec(httpStatus, status, uuid, invoiceCodeNumber, eventSeqNo, sourceNumber, vlink)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
    }
}

func UpdateInvoiceSubmittedDocError(eventSeqNo string, einvoiceCode string, subInvoiceCode string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_DOC SET PROCESSED_FLAG = 'Y' WHERE EVENT_SEQ_NO = :eventSeqNo AND EINVOICE_CODE = :einvoiceCode AND SUBMISSION_INVOICE_CODE_NO = :subInvoiceCode`
    stmt, err := tx.Prepare(q)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    defer stmt.Close()

    _, err = stmt.Exec(eventSeqNo, einvoiceCode, subInvoiceCode)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
    }
}

func UpdateInvoiceSubmittedDoc(uuid string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_DOC SET PROCESSED_FLAG = 'Y' WHERE DOCUMENT_UUID = :uuid`
    stmt, err := tx.Prepare(q)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    defer stmt.Close()

    _, err = stmt.Exec(uuid)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
    }
}

func GetInvoiceSubmittedDoc() (dbmodel.EINVOICE_SUBMITTED_DOC, error) {
    o := dbmodel.EINVOICE_SUBMITTED_DOC{}
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT DOCUMENT_UUID, EVENT_SEQ_NO, EINVOICE_CODE, SUBMISSION_INVOICE_CODE_NO 
        FROM EINVOICE_SUBMITTED_DOC 
        WHERE PROCESSED_FLAG = 'N' AND DOCUMENT_UUID IS NOT NULL
        ORDER BY SUBMISSION_DATETIME FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    if rows.Next() {
        err := rows.Scan(&o.DOCUMENT_UUID, &o.EVENT_SEQ_NO, &o.EINVOICE_CODE, &o.SUBMISSION_INVOICE_CODE_NO)

        if err != nil {
            utils.LogError(err)
            return o, err
        }
    }

    return o, nil
}

func InsertSubmittedDocDetail(md fiber.Map, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    uuid := md["IRBM Unique Identifier Number uuid"].(string)
    longId := md["LongID"].(string)
    internalId := md["Source Invoıce Number"].(string)
    typeName := md["Source Document Code"].(string)
    ver := md["e-Invoice Version"].(string)

    issuerTin := md["Seller TIN"].(string)
    issuerName := md["Seller Name"].(string)
    receiverId := md["Buyer TIN"].(string)
    receiverName := md["Buyer Name"].(string)
    dateTimeIssued := md["Invoice Date Local"].(string)

    var dateTimeReceived string
    var dateTimeValidated string
    if md["DateTime Validation Local"] != nil {
        dateTimeValidated = md["DateTime Validation Local"].(string)
        dateTimeReceived = dateTimeValidated
    }

    stotalExcludingTax := md["Total Excluding Tax"].(string)
    totalExcludingTax, e := strconv.ParseFloat(stotalExcludingTax, 64)
    if e != nil {
        totalExcludingTax = 0.00
    }

    totalDiscount := 0
    totalNetAmount := totalExcludingTax

    stotalPayableAmount := md["Total Payable Amount"].(string)
    totalPayableAmount, e := strconv.ParseFloat(stotalPayableAmount, 64)
    if e != nil {
        totalPayableAmount = 0.00
    }

    status := "Valid"
    var cancelDateTime string
    var rejectRequestDateTime string
    var documentStatusReason string
    createdByUserId := md["Entity Code"].(string)
    vStatus := status

    q := `DELETE FROM EINVOICE_SUBMITTED_DOC_DETAIL WHERE DOCUMENT_UUID = :uuid`
    _, err := db.Exec(q, uuid)
    if err != nil {
        utils.LogError(err)
    }

    q = `INSERT INTO EINVOICE_SUBMITTED_DOC_DETAIL
        (DOCUMENT_UUID, LONG_ID, INTERNAL_ID, DOC_TYPE_NAME, DOC_TYPE_VERSION, 
        ISSUER_TIN, ISSUER_NAME, RECEIVER_ID, RECEIVER_NAME, ISSUED_DATETIME, 
        RECEIVED_DATETIME, VALIDATED_DATETIME, TOTAL_EXCLUDING_TAX, TOTAL_DISCOUNT, TOTAL_NET_AMOUNT, 
        TOTAL_PAYABLE_AMOUNT, STATUS, CANCEL_DATETIME, REJECT_REQ_DATETIME, DOC_STATUS_REASON, 
        CREATED_BY_USER, VALIDATION_RESULT_STATUS)
        VALUES(:uuid, :longId, :internalId, :typeName, :ver, 
        :issuerTin, :issuerName, :receiverId, :receiverName, :dateTimeIssued, 
        :dateTimeReceived, :dateTimeValidated, :totalExcludingTax, :totalDiscount, :totalNetAmount, 
        :totalPayableAmount, :status, :cancelDateTime, :rejectRequestDateTime, :documentStatusReason, :createdByUserId, :vStatus)`
    stmt, err := tx.Prepare(q)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    defer stmt.Close()

    _, err = stmt.Exec(uuid, longId, internalId, typeName, ver,
        issuerTin, issuerName, receiverId, receiverName, dateTimeIssued,
        dateTimeReceived, dateTimeValidated, totalExcludingTax, totalDiscount, totalNetAmount,
        totalPayableAmount, status, cancelDateTime, rejectRequestDateTime, documentStatusReason, createdByUserId, vStatus)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
    }
}

func GetInvoiceSubmittedDocQr(einvoiceCode string) ([]byte, error) {
    s := ""
    var data []byte
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return data, nil
    }

    q := `SELECT VALIDATION_LINK_QR_BASE64 FROM EINVOICE_SUBMITTED_DOC WHERE EINVOICE_CODE = :einvoiceCode FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, einvoiceCode)
    if err != nil {
        utils.LogError(err)
        return data, err
    }

    defer rows.Close()

    var VALIDATION_LINK_QR_BASE64 sql.NullString

    if rows.Next() {
        err := rows.Scan(&VALIDATION_LINK_QR_BASE64)

        if err != nil {
            utils.LogError(err)
            return data, err
        }

        s = VALIDATION_LINK_QR_BASE64.String
    } else {
        return nil, nil
    }

    decoded, err := utils.GetQrImage(s)
    if err != nil {
        return data, err
    }

    return decoded, nil
}
