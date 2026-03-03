package dbmodel

import (
    "database/sql"
    "einvoiceih/utils"
    "fmt"
)

type EINVOICE_SUBMITTED_CSV struct {
    EVENT_SEQ_NO       sql.NullString
    EINVOICE_CODE      sql.NullString
    EINVOICE_TYPE_CODE sql.NullString
    EINVOICE_PORTION   sql.NullString
    CSV_FILENAME       sql.NullString
}

type INTF_INT_EINVOICE_EVENTS struct {
    EVENT_SEQ_NO           sql.NullString
    IH_MIDDLEWARE_FILENAME sql.NullString
    EINVOICE_TYPE_CODE     sql.NullString
    EINVOICE_CODE          sql.NullString
    INVOICE_PORTION        sql.NullString
}

type INTF_INT_EINVOICE_IH_MIDDLEWARE struct {
    EVENT_SEQ_NO                   sql.NullString
    EINVOICE_VERSION               sql.NullString
    EINVOICE_TYPE_CODE             sql.NullString
    EINVOICE_CODE                  sql.NullString
    EINVOICE_DATE                  sql.NullString
    CURRENCY_CODE                  sql.NullString
    PAYMENT_MODE                   sql.NullString
    SUPPLIER_BANK_ACC              sql.NullString
    SUPPLIER_NAME                  sql.NullString
    SUPPLIER_TIN                   sql.NullString
    SUPPLIER_TIN_SCHEME_ID         sql.NullString
    SUPPLIER_REG_ID                sql.NullString
    SUPPLIER_SST_REG_NO            sql.NullString
    SUPPLIER_TOURISM_TAX_REG_NO    sql.NullString
    SUPPLIER_EMAIL                 sql.NullString
    SUPPLIER_MSIC_CODE             sql.NullString
    SUPPLIER_BIZ_ACTY_DESC         sql.NullString
    SUPPLIER_CONTACT_NO            sql.NullString
    SUPPLIER_ADDRESS_0             sql.NullString
    SUPPLIER_ADDRESS_1             sql.NullString
    SUPPLIER_ADDRESS_2             sql.NullString
    SUPPLIER_ADDRESS_POSTAL        sql.NullString
    SUPPLIER_ADDRESS_CITY          sql.NullString
    SUPPLIER_ADDRESS_STATE         sql.NullString
    SUPPLIER_ADDRESS_COUNTRY       sql.NullString
    BUYER_NAME                     sql.NullString
    BUYER_TIN                      sql.NullString
    BUYER_TIN_SCHEME_ID            sql.NullString
    BUYER_REG_ID                   sql.NullString
    BUYER_SST_REG_NO               sql.NullString
    BUYER_EMAIL                    sql.NullString
    BUYER_CONTACT_NO               sql.NullString
    BUYER_ADDRESS_0                sql.NullString
    BUYER_ADDRESS_1                sql.NullString
    BUYER_ADDRESS_2                sql.NullString
    BUYER_ADDRESS_POSTAL           sql.NullString
    BUYER_ADDRESS_CITY             sql.NullString
    BUYER_ADDRESS_STATE            sql.NullString
    BUYER_ADDRESS_COUNTRY          sql.NullString
    TOTAL_NET_AMT                  sql.NullString
    SUM_OF_ALLOWANCES              sql.NullString
    TOTAL_EXCLUDING_TAX            sql.NullString
    TOTAL_TAX_AMT                  sql.NullString
    TOTAL_INCLUDING_TAX            sql.NullString
    ROUNDING_AMT                   sql.NullString
    TOTAL_PAYABLE_AMT              sql.NullString
    TOTAL_DISCOUNT_VALUE           sql.NullString
    TOTAL_NO_INV_LINES             sql.NullInt32
    TOTAL_TAXABLE_AMT_PER_TAX_TYPE sql.NullString
    TAX_TYPE                       sql.NullString
    BILL_DETAILS_SEQ_NO            sql.NullInt32
    ITEM_CLASSIFICATION_CODE       sql.NullString
    ITEM_CLASSIFICATION_CLASS      sql.NullString
    ITEM_DESC                      sql.NullString
    ITEM_UNIT_PRICE                sql.NullString
    ITEM_QUANTITY                  sql.NullString
    ITEM_SUBTOTAL                  sql.NullString
    ITEM_TAX_AMT                   sql.NullString
    ITEM_TOTAL_EXCLUDING_TAX       sql.NullString
    ITEM_NETT_AMT                  sql.NullString
    ITEM_DISCOUNT_AMT              sql.NullString
    INVOICE_LINE_NET_AMT           sql.NullString
    IHP_FACILITY_CODE              sql.NullString
    IHP_DOCTOR_CODE                sql.NullString
    PDF_DATE                       sql.NullString
    PDF_DESC                       sql.NullString
    PDF_UNIT                       sql.NullString
    PDF_GROSS_CHARGES              sql.NullString
    PDF_DISCOUNT                   sql.NullString
    PDF_TAX                        sql.NullString
    PDF_PAYABLE                    sql.NullString
    PDF_BILL_GROUP_DESC            sql.NullString
    PDF_PATIENT                    sql.NullString
    PDF_ADDRESS                    sql.NullString
    PDF_RN                         sql.NullString
    PDF_BILLNO_INVNO               sql.NullString
    PDF_INVOICE_DATE               sql.NullString
    PDF_VISIT_NO                   sql.NullString
    PDF_ADM_DATE                   sql.NullString
    PDF_DISC_DATE                  sql.NullString
    PDF_WARD_BED                   sql.NullString
    PDF_LOS                        sql.NullString
    PDF_CONSULTANT                 sql.NullString
    PDF_TOTAL_BILL                 sql.NullString
    RECORD_RUNNING_NO              sql.NullInt32
    PDF_CREDIT_NOTE                sql.NullString
    PDF_CREDIT_NOTE_DATE           sql.NullString
    PDF_ORIGINAL_INVOICE_NO        sql.NullString
    PDF_REASON                     sql.NullString
    INV_DOC_REF                    sql.NullString
    INV_IRB_DOC_UUID               sql.NullString
    PDF_ORIGINAL_INVOICE_DATE      sql.NullString
    PDF_REMARKS                    sql.NullString
    TAX_RATE                       sql.NullString
    TOTAL_LINES_PER_TAX_CODE       sql.NullInt32
    TAX_CATEGORY_RATE              sql.NullString
    INVOICE_TOTAL_TAX_AMT          sql.NullFloat64
    TOTAL_TAX_TYPE                 sql.NullString
    BUYER_TIN_DATA                 string
    SUPPLIER_BRN                   string
    SUPPLIER_ID                    string
    TOTAL_NO_INV_LINES_VAL         string
    BILL_DETAILS_SEQ_NO_VAL        string
    ITEM_QUANTITY_VAL              string
    TAX_TYPE_VAL                   string
    TAX_CATEGORY_TAX_AMOUNT        string
    TOTAL_LINES_PER_TAX_CODE_VAL   string
    INVOICE_TOTAL_TAX_AMT_VAL      string
}

func (o *INTF_INT_EINVOICE_IH_MIDDLEWARE) SetData(first bool) {
    o.TOTAL_NO_INV_LINES_VAL = ""
    o.BILL_DETAILS_SEQ_NO_VAL = ""
    o.ITEM_QUANTITY_VAL = ""
    o.TAX_TYPE_VAL = o.TAX_TYPE.String
    o.TAX_CATEGORY_TAX_AMOUNT = utils.GetQuote("0.00")
    o.SUPPLIER_BRN = ""
    o.SUPPLIER_ID = ""
    o.TOTAL_LINES_PER_TAX_CODE_VAL = ""

    if o.SUPPLIER_TIN_SCHEME_ID.String == "BRN" {
        o.SUPPLIER_BRN = o.SUPPLIER_REG_ID.String
    }

    if o.SUPPLIER_TIN_SCHEME_ID.String == "NRIC" {
        o.SUPPLIER_ID = o.SUPPLIER_REG_ID.String
    }

    if o.TOTAL_NO_INV_LINES.Valid {
        o.TOTAL_NO_INV_LINES_VAL = fmt.Sprintf("%d", o.TOTAL_NO_INV_LINES.Int32)
    }

    if o.BILL_DETAILS_SEQ_NO.Valid {
        o.BILL_DETAILS_SEQ_NO_VAL = fmt.Sprintf("%d", o.BILL_DETAILS_SEQ_NO.Int32)
    }

    if o.ITEM_QUANTITY.Valid {
        o.ITEM_QUANTITY_VAL = o.ITEM_QUANTITY.String
    }

    if o.TOTAL_LINES_PER_TAX_CODE.Valid {
        o.TOTAL_LINES_PER_TAX_CODE_VAL = fmt.Sprintf("%d", o.TOTAL_LINES_PER_TAX_CODE.Int32)
    }

    if o.INVOICE_TOTAL_TAX_AMT.Valid {
        o.INVOICE_TOTAL_TAX_AMT_VAL = fmt.Sprintf("%.2f", o.INVOICE_TOTAL_TAX_AMT.Float64)
    }

    if first == false {
        o.TAX_TYPE_VAL = ""
        o.TAX_CATEGORY_TAX_AMOUNT = ""
    }

    if o.TOTAL_TAXABLE_AMT_PER_TAX_TYPE.String != "" {
        o.TAX_TYPE_VAL = o.TAX_TYPE.String
    }
}

func (o *INTF_INT_EINVOICE_IH_MIDDLEWARE) GetCsv(tin string, first bool) []string {
    if o.EINVOICE_TYPE_CODE.String != "01" {
        return o.GetCsvCN(tin, first)
    }

    return o.GetCsvInvoice(tin, first)
}

func (o *INTF_INT_EINVOICE_IH_MIDDLEWARE) GetCsvInvoice(tin string, first bool) []string {
    o.SetData(first)
    return []string{
        o.EINVOICE_VERSION.String,
        o.EINVOICE_TYPE_CODE.String,
        o.EINVOICE_CODE.String,
        o.EINVOICE_DATE.String[:10],
        o.EINVOICE_DATE.String[11:16],
        o.CURRENCY_CODE.String,
        o.PAYMENT_MODE.String,
        o.SUPPLIER_BANK_ACC.String,
        utils.GetQuote(o.SUPPLIER_NAME.String),
        o.SUPPLIER_TIN.String,
        // 1

        o.SUPPLIER_TIN_SCHEME_ID.String,
        o.SUPPLIER_BRN,
        o.SUPPLIER_ID,
        o.SUPPLIER_SST_REG_NO.String,
        o.SUPPLIER_TOURISM_TAX_REG_NO.String,
        utils.GetQuote(o.SUPPLIER_EMAIL.String),
        o.SUPPLIER_MSIC_CODE.String,
        utils.GetQuote(o.SUPPLIER_BIZ_ACTY_DESC.String),
        o.SUPPLIER_CONTACT_NO.String,
        utils.GetQuote(o.SUPPLIER_ADDRESS_0.String),
        // 2

        utils.GetQuote(o.SUPPLIER_ADDRESS_1.String),
        utils.GetQuote(o.SUPPLIER_ADDRESS_2.String),
        utils.GetQuote(o.SUPPLIER_ADDRESS_POSTAL.String),
        utils.GetQuote(o.SUPPLIER_ADDRESS_CITY.String),
        o.SUPPLIER_ADDRESS_STATE.String,
        o.SUPPLIER_ADDRESS_COUNTRY.String,
        utils.GetQuote(o.BUYER_NAME.String),
        tin,
        o.BUYER_TIN_SCHEME_ID.String,
        "",
        // 3

        "",
        o.BUYER_REG_ID.String,
        o.BUYER_SST_REG_NO.String,
        "",
        utils.GetQuote(o.BUYER_EMAIL.String),
        o.BUYER_CONTACT_NO.String,
        utils.GetQuote(o.BUYER_ADDRESS_0.String),
        utils.GetQuote(o.BUYER_ADDRESS_1.String),
        utils.GetQuote(o.BUYER_ADDRESS_2.String),
        utils.GetQuote(o.BUYER_ADDRESS_POSTAL.String),
        // 4

        utils.GetQuote(o.BUYER_ADDRESS_CITY.String),
        o.BUYER_ADDRESS_STATE.String,
        o.BUYER_ADDRESS_COUNTRY.String,
        utils.GetQuote(o.TOTAL_NET_AMT.String),
        utils.GetQuote(o.SUM_OF_ALLOWANCES.String),
        "",
        utils.GetQuote(o.TOTAL_NET_AMT.String),
        utils.GetQuote(o.TOTAL_EXCLUDING_TAX.String),
        utils.GetQuote(o.INVOICE_TOTAL_TAX_AMT_VAL),
        utils.GetQuote(o.TOTAL_INCLUDING_TAX.String),
        // 5

        "",
        utils.GetQuote(o.ROUNDING_AMT.String),
        utils.GetQuote(o.TOTAL_PAYABLE_AMT.String),
        utils.GetQuote(o.TOTAL_DISCOUNT_VALUE.String),
        "",
        "",
        o.TOTAL_NO_INV_LINES_VAL,
        o.TAX_CATEGORY_TAX_AMOUNT,
        o.TOTAL_LINES_PER_TAX_CODE_VAL,
        "",
        // 6

        utils.GetQuote(o.TOTAL_TAXABLE_AMT_PER_TAX_TYPE.String),
        o.TOTAL_TAX_TYPE.String,
        "",
        "",
        "",
        utils.GetQuote(o.TOTAL_TAX_AMT.String),
        utils.GetQuote(o.TAX_CATEGORY_RATE.String),
        utils.GetQuote(o.TOTAL_TAX_AMT.String),
        "",
        o.BILL_DETAILS_SEQ_NO_VAL,
        // 7

        o.ITEM_CLASSIFICATION_CODE.String,
        utils.GetQuote(o.ITEM_CLASSIFICATION_CLASS.String),
        "",
        "",
        utils.GetQuote(o.ITEM_DESC.String),
        "",
        utils.GetQuote(o.ITEM_UNIT_PRICE.String),
        o.ITEM_QUANTITY_VAL,
        "",
        utils.GetQuote(o.ITEM_SUBTOTAL.String),
        // 8

        o.TAX_TYPE.String,
        "",
        "",
        "",
        "",
        o.TAX_TYPE.String,
        utils.GetQuote(o.TAX_RATE.String),
        utils.GetQuote(o.ITEM_TAX_AMT.String),
        "",
        "",
        // 9

        utils.GetQuote(o.ITEM_TOTAL_EXCLUDING_TAX.String),
        utils.GetQuote(o.INVOICE_LINE_NET_AMT.String),
        utils.GetQuote(o.ITEM_NETT_AMT.String),
        o.IHP_FACILITY_CODE.String,
        o.IHP_DOCTOR_CODE.String,
        o.BILL_DETAILS_SEQ_NO_VAL,
        "Line",
        "1",
        "FALSE",
        "95",
        // 10

        "Discount",
        utils.GetQuote(o.ITEM_DISCOUNT_AMT.String),
        o.PDF_DATE.String,
        utils.GetQuote(o.PDF_DESC.String),
        o.PDF_UNIT.String,
        utils.GetQuote(o.PDF_GROSS_CHARGES.String),
        utils.GetQuote(o.PDF_DISCOUNT.String),
        utils.GetQuote(o.PDF_TAX.String),
        utils.GetQuote(o.PDF_PAYABLE.String),
        utils.GetQuote(o.PDF_BILL_GROUP_DESC.String),
        // 11

        utils.GetQuote(o.PDF_PATIENT.String),
        utils.GetQuote(o.PDF_ADDRESS.String),
        o.PDF_RN.String,
        o.PDF_BILLNO_INVNO.String,
        o.PDF_INVOICE_DATE.String,
        o.PDF_VISIT_NO.String,
        o.PDF_ADM_DATE.String,
        o.PDF_DISC_DATE.String,
        o.PDF_WARD_BED.String,
        o.PDF_LOS.String,
        // 12

        utils.GetQuote(o.PDF_CONSULTANT.String),
        utils.GetQuote(o.PDF_TOTAL_BILL.String),
    }
}

func (o *INTF_INT_EINVOICE_IH_MIDDLEWARE) GetCsvCN(tin string, first bool) []string {
    o.SetData(first)
    return []string{
        o.EINVOICE_VERSION.String,
        o.EINVOICE_TYPE_CODE.String,
        o.EINVOICE_CODE.String,
        o.EINVOICE_DATE.String[:10],
        o.EINVOICE_DATE.String[11:16],
        o.CURRENCY_CODE.String,
        o.PAYMENT_MODE.String,
        o.SUPPLIER_BANK_ACC.String,
        utils.GetQuote(o.SUPPLIER_NAME.String),
        o.SUPPLIER_TIN.String,
        // 1

        o.SUPPLIER_TIN_SCHEME_ID.String,
        o.SUPPLIER_BRN,
        o.SUPPLIER_ID,
        o.SUPPLIER_SST_REG_NO.String,
        o.SUPPLIER_TOURISM_TAX_REG_NO.String,
        utils.GetQuote(o.SUPPLIER_EMAIL.String),
        o.SUPPLIER_MSIC_CODE.String,
        utils.GetQuote(o.SUPPLIER_BIZ_ACTY_DESC.String),
        o.SUPPLIER_CONTACT_NO.String,
        utils.GetQuote(o.SUPPLIER_ADDRESS_0.String),
        // 2

        utils.GetQuote(o.SUPPLIER_ADDRESS_1.String),
        utils.GetQuote(o.SUPPLIER_ADDRESS_2.String),
        utils.GetQuote(o.SUPPLIER_ADDRESS_POSTAL.String),
        utils.GetQuote(o.SUPPLIER_ADDRESS_CITY.String),
        o.SUPPLIER_ADDRESS_STATE.String,
        o.SUPPLIER_ADDRESS_COUNTRY.String,
        utils.GetQuote(o.BUYER_NAME.String),
        tin,
        o.BUYER_TIN_SCHEME_ID.String,
        "",
        // 3

        "",
        o.BUYER_REG_ID.String,
        o.BUYER_SST_REG_NO.String,
        "",
        utils.GetQuote(o.BUYER_EMAIL.String),
        o.BUYER_CONTACT_NO.String,
        utils.GetQuote(o.BUYER_ADDRESS_0.String),
        utils.GetQuote(o.BUYER_ADDRESS_1.String),
        utils.GetQuote(o.BUYER_ADDRESS_2.String),
        utils.GetQuote(o.BUYER_ADDRESS_POSTAL.String),
        // 4

        utils.GetQuote(o.BUYER_ADDRESS_CITY.String),
        o.BUYER_ADDRESS_STATE.String,
        o.BUYER_ADDRESS_COUNTRY.String,
        utils.GetQuote(o.TOTAL_NET_AMT.String),
        utils.GetQuote(o.SUM_OF_ALLOWANCES.String),
        "",
        utils.GetQuote(o.TOTAL_NET_AMT.String),
        utils.GetQuote(o.TOTAL_EXCLUDING_TAX.String),
        utils.GetQuote(o.INVOICE_TOTAL_TAX_AMT_VAL),
        utils.GetQuote(o.TOTAL_INCLUDING_TAX.String),
        // 5

        "",
        utils.GetQuote(o.ROUNDING_AMT.String),
        utils.GetQuote(o.TOTAL_PAYABLE_AMT.String),
        utils.GetQuote(o.TOTAL_DISCOUNT_VALUE.String),
        "",
        "",
        o.TOTAL_NO_INV_LINES_VAL,
        o.TAX_CATEGORY_TAX_AMOUNT,
        o.TOTAL_LINES_PER_TAX_CODE_VAL,
        "",
        // 6

        utils.GetQuote(o.TOTAL_TAXABLE_AMT_PER_TAX_TYPE.String),
        o.TOTAL_TAX_TYPE.String,
        "",
        "",
        "",
        utils.GetQuote(o.TOTAL_TAX_AMT.String),
        utils.GetQuote(o.TAX_CATEGORY_RATE.String),
        utils.GetQuote(o.TOTAL_TAX_AMT.String),
        "",
        o.BILL_DETAILS_SEQ_NO_VAL,
        // 7

        o.ITEM_CLASSIFICATION_CODE.String,
        utils.GetQuote(o.ITEM_CLASSIFICATION_CLASS.String),
        "",
        "",
        utils.GetQuote(o.ITEM_DESC.String),
        "",
        utils.GetQuote(o.ITEM_UNIT_PRICE.String),
        o.ITEM_QUANTITY_VAL,
        "",
        utils.GetQuote(o.ITEM_SUBTOTAL.String),
        // 8

        o.TAX_TYPE.String,
        "",
        "",
        "",
        "",
        o.TAX_TYPE.String,
        utils.GetQuote(o.TAX_RATE.String),
        utils.GetQuote(o.ITEM_TAX_AMT.String),
        "",
        "",
        // 9

        utils.GetQuote(o.ITEM_TOTAL_EXCLUDING_TAX.String),
        utils.GetQuote(o.INVOICE_LINE_NET_AMT.String),
        utils.GetQuote(o.ITEM_NETT_AMT.String),
        o.INV_DOC_REF.String,
        o.INV_IRB_DOC_UUID.String,
        o.IHP_FACILITY_CODE.String,
        o.IHP_DOCTOR_CODE.String,
        o.BILL_DETAILS_SEQ_NO_VAL,
        "Line",
        "1",
        // 10

        "FALSE",
        "95",
        "Discount",
        utils.GetQuote(o.ITEM_DISCOUNT_AMT.String),
        o.PDF_DATE.String,
        utils.GetQuote(o.PDF_DESC.String),
        o.PDF_UNIT.String,
        utils.GetQuote(o.PDF_GROSS_CHARGES.String),
        utils.GetQuote(o.PDF_DISCOUNT.String),
        utils.GetQuote(o.PDF_TAX.String),
        // 11

        utils.GetQuote(o.PDF_PAYABLE.String),
        utils.GetQuote(o.PDF_BILL_GROUP_DESC.String),
        utils.GetQuote(o.PDF_PATIENT.String),
        utils.GetQuote(o.PDF_ADDRESS.String),
        o.PDF_RN.String,
        o.PDF_CREDIT_NOTE.String,
        o.PDF_CREDIT_NOTE_DATE.String,
        o.PDF_ORIGINAL_INVOICE_NO.String,
        o.PDF_ORIGINAL_INVOICE_DATE.String,
        utils.GetQuote(o.PDF_REASON.String),
        // 12

        utils.GetQuote(o.PDF_REMARKS.String),
        utils.GetQuote(o.PDF_TOTAL_BILL.String),
    }
}

func GetCsvHeader(t string) []string {
    if t != "01" {
        return GetCsvCNHeader()
    }

    return GetCsvInvoiceHeader()
}

func GetCsvInvoiceHeader() []string {
    return []string{
        "e-Invoice Version",
        "e-Invoice Type Code",
        "e-Invoice Number",
        "e-Invoice Date",
        "e-Invoice Time",
        "Invoice Currency Code",
        "Payment Mode",
        "Supplier's Bank Account Number",
        "Supplier's Name",
        "Supplier's TIN",
        // 1

        "Supplier's Category",
        "Supplier's Business Registration Number",
        "Supplier's Identification Number / Passport Number",
        "Supplier's SST Registration Number",
        "Supplier's Tourism Tax Registration Number",
        "Supplier's e-mail",
        "Supplier's Malaysia Standard Industrial Classification (MSIC) Code",
        "Supplier's Business Activity Description",
        "Supplier's Contact Number",
        "Supplier's Address Line 0",
        // 2

        "Supplier's Address Line 1",
        "Supplier's Address Line 2",
        "Supplier's Postal Zone",
        "Supplier's City Name",
        "Supplier's State",
        "Supplier's Country",
        "Buyer's Name",
        "Buyer's TIN",
        "Buyer's Category",
        "Buyer's Subcategory",
        // 3

        "Buyer's Business Registration Number",
        "Buyer's Identification Number / Passport Number",
        "Buyer's SST Registration Number",
        "Buyer's contact point (Person Name)",
        "Buyer's e-mail",
        "Buyer's Contact Number",
        "Buyer's Address Line 0",
        "Buyer's Address Line 1",
        "Buyer's Address Line 2",
        "Buyer's Postal Zone",
        // 4

        "Buyer's City Name",
        "Buyer's State",
        "Buyer's Country",
        "Sum of Invoice line net amount",
        "Sum of allowances on document level",
        "Total Fee / Charge Amount",
        "Total Net Amount",
        "Total Excluding Tax",
        "Total Tax Amount",
        "Total Including Tax",
        // 5

        "Paid amount",
        "Rounding Amount",
        "Total Payable Amount",
        "Total Discount Value",
        "Invoice Additional Discount Amount",
        "Invoice Additional Fee Amount",
        "Total number of invoice lines",
        "TAX category tax amount in accounting currency",
        "No of lines based on TAX category code",
        "TAX category code for tax category tax amount in accounting currency",
        // 6

        "Total Taxable Amount Per Tax Type",
        "TaxCategory Id",
        "TaxCategory schemeID",
        "TaxCategory schemeAgencyID",
        "TaxCategory schemeAgency code",
        "Total Tax Amount Per Tax Type",
        "TAX category rate",
        "Amount Exempted from Tax",
        "Details of Tax Exemption",
        "InvoiceLineID",
        // 7

        "ClassificationCode",
        "ClassificationClass",
        "Product Tariff Code",
        "Product Tariff Class",
        "Description of Product or Service",
        "Country of Origin",
        "Unit Price",
        "Quantity",
        "Measurement",
        "Subtotal",
        // 8

        "TaxCategory Id_1",
        "TaxCategory schemeID_1",
        "TaxCategory schemeAgencyID_1",
        "TaxCategory schemeAgency code_1",
        "SST Tax Category",
        "Tax Type",
        "Tax Rate",
        "Tax Amount",
        "Details of Tax Exemption_1",
        "Amount Exempted from Tax_1",
        // 9

        "Total Excluding Tax2",
        "Invoice line net amount",
        "Nett Amount",
        "IHPfacilityCode",
        "IHPDoctorCode",
        "InvoiceItemLinenumber",
        "AllowanceCharge",
        "ChargeID",
        "ChargeIndicator",
        "AllowanceChargeReasonCode",
        // 10

        "AllowanceChargeReason",
        "Amount",
        "PDF_DATE",
        "PDF_DESCRIPTION",
        "PDF_UNIT",
        "PDF_GROSS_CHARGES_RM",
        "PDF_DISCOUNT_RM",
        "PDF_TAX_RM",
        "PDF_PAYABLE_RM",
        "PDF_BILLING_GROUP_DESCRIPTION",
        // 11

        "PDF_PATIENT",
        "PDF_ADDRESS",
        "PDF_RN",
        "PDF_BILLNO_INVNO",
        "PDF_INVOICE_DATE",
        "PDF_VISIT_NO",
        "PDF_ADM_DATE",
        "PDF_DISC_DATE",
        "PDF_WARD_BED",
        "PDF_LOS",
        // 12

        "PDF_CONSULTANT",
        "PDF_TOTAL_BILL",
    }
}

func GetCsvCNHeader() []string {
    return []string{
        "e-Invoice Version",
        "e-Invoice Type Code",
        "e-Invoice Number",
        "e-Invoice Date",
        "e-Invoice Time",
        "Invoice Currency Code",
        "Payment Mode",
        "Supplier's Bank Account Number",
        "Supplier's Name",
        "Supplier's TIN",
        // 1

        "Supplier's Category",
        "Supplier's Business Registration Number",
        "Supplier's Identification Number / Passport Number",
        "Supplier's SST Registration Number",
        "Supplier's Tourism Tax Registration Number",
        "Supplier's e-mail",
        "Supplier's Malaysia Standard Industrial Classification (MSIC) Code",
        "Supplier's Business Activity Description",
        "Supplier's Contact Number",
        "Supplier's Address Line 0",
        // 2

        "Supplier's Address Line 1",
        "Supplier's Address Line 2",
        "Supplier's Postal Zone",
        "Supplier's City Name",
        "Supplier's State",
        "Supplier's Country",
        "Buyer's Name",
        "Buyer's TIN",
        "Buyer's Category",
        "Buyer's Subcategory",
        // 3

        "Buyer's Business Registration Number",
        "Buyer's Identification Number / Passport Number",
        "Buyer's SST Registration Number",
        "Buyer's contact point (Person Name)",
        "Buyer's e-mail",
        "Buyer's Contact Number",
        "Buyer's Address Line 0",
        "Buyer's Address Line 1",
        "Buyer's Address Line 2",
        "Buyer's Postal Zone",
        // 4

        "Buyer's City Name",
        "Buyer's State",
        "Buyer's Country",
        "Sum of Invoice line net amount",
        "Sum of allowances on document level",
        "Total Fee / Charge Amount",
        "Total Net Amount",
        "Total Excluding Tax",
        "Total Tax Amount",
        "Total Including Tax",
        // 5

        "Paid amount",
        "Rounding Amount",
        "Total Payable Amount",
        "Total Discount Value",
        "Invoice Additional Discount Amount",
        "Invoice Additional Fee Amount",
        "Total number of invoice lines",
        "TAX category tax amount in accounting currency",
        "No of lines based on TAX category code",
        "TAX category code for tax category tax amount in accounting currency",
        // 6

        "Total Taxable Amount Per Tax Type",
        "TaxCategory Id",
        "TaxCategory schemeID",
        "TaxCategory schemeAgencyID",
        "TaxCategory schemeAgency code",
        "Total Tax Amount Per Tax Type",
        "TAX category rate",
        "Amount Exempted from Tax",
        "Details of Tax Exemption",
        "InvoiceLineID",
        // 7

        "ClassificationCode",
        "ClassificationClass",
        "Product Tariff Code",
        "Product Tariff Class",
        "Description of Product or Service",
        "Country of Origin",
        "Unit Price",
        "Quantity",
        "Measurement",
        "Subtotal",
        // 8

        "TaxCategory Id_1",
        "TaxCategory schemeID_1",
        "TaxCategory schemeAgencyID_1",
        "TaxCategory schemeAgency code_1",
        "SST Tax Category",
        "Tax Type",
        "Tax Rate",
        "Tax Amount",
        "Details of Tax Exemption_1",
        "Amount Exempted from Tax_1",
        // 9

        "Total Excluding Tax2",
        "Invoice line net amount",
        "Nett Amount",
        "InvoiceDocumentReference",
        "Invoice IRBM Unique Identifier Number",
        "IHPfacilityCode",
        "IHPDoctorCode",
        "InvoiceItemLinenumber",
        "AllowanceCharge",
        "ChargeID",
        // 10

        "ChargeIndicator",
        "AllowanceChargeReasonCode",
        "AllowanceChargeReason",
        "Amount",
        "PDF_DATE",
        "PDF_DESCRIPTION",
        "PDF_UNIT",
        "PDF_GROSS_CHARGES_RM",
        "PDF_DISCOUNT_RM",
        "PDF_TAX_RM",
        // 11

        "PDF_PAYABLE_RM",
        "PDF_BILLING_GROUP_DESCRIPTION",
        "PDF_PATIENT",
        "PDF_ADDRESS",
        "PDF_RN",
        "PDF_CREDIT_NOTE",
        "PDF_CREDIT_NOTE_DATE",
        "PDF_ORIGINAL_INVOICE_NO",
        "PDF_ORIGINAL_INVOICE_DATE",
        "PDF_REASON",
        // 12

        "PDF_REMARKS",
        "PDF_TOTAL_BILL_AMOUNT",
    }
}

type EINVOICE_SUBMITTED_DOC struct {
    EVENT_SEQ_NO               sql.NullString
    EINVOICE_CODE              sql.NullString
    DOCUMENT_UUID              sql.NullString
    SUBMISSION_INVOICE_CODE_NO sql.NullString
}
