package utils

import (
    "context"
    "crypto/sha256"
    "crypto/tls"
    "einvoiceih/config"
    "einvoiceih/model"
    b64 "encoding/base64"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "strconv"
    "strings"
    "time"

    "github.com/go-playground/validator/v10"
    "github.com/go-resty/resty/v2"
    "github.com/gofiber/fiber/v3"
    "github.com/pkg/sftp"
    "github.com/rs/zerolog"
    qrcode "github.com/skip2/go-qrcode"
    "github.com/ztrue/tracerr"
    "golang.org/x/crypto/ssh"
    "gopkg.in/gomail.v2"
)

type StructValidator struct {
    Xvalidate *validator.Validate
}

func (v *StructValidator) Validate(out any) error {
    return v.Xvalidate.Struct(out)
}

type SFTP struct {
    Con          *ssh.Client
    Client       *sftp.Client
    failMailSent bool
    isDoc        bool
}

var (
    Setting      model.Setting
    Logger       zerolog.Logger
    iLogger      zerolog.Logger
    authToken    string
    authTokenDoc string
    SftpIHP      SFTP
    SftpDoc      SFTP
    client       *resty.Client
)

func SetSetting() {
    client = resty.New()
    Setting = model.Setting{
        DB_URL:          config.Config("DB_URL"),
        DB_PORT:         config.Config("DB_PORT"),
        DB_SERVER:       config.Config("DB_SERVER"),
        DB_SERVICE:      config.Config("DB_SERVICE"),
        DB_USER:         config.Config("DB_USER"),
        DB_PASSWORD:     config.Config("DB_PASSWORD"),
        PORT:            config.Config("PORT"),
        API_BASE_URL:    config.Config("API_BASE_URL"),
        LOGIN_ID:        config.Config("LOGIN_ID"),
        PASSWORD:        config.Config("PASSWORD"),
        DOMAIN:          config.Config("DOMAIN"),
        LOGIN_ID_DOC:    config.Config("LOGIN_ID_DOC"),
        PASSWORD_DOC:    config.Config("PASSWORD_DOC"),
        DOMAIN_DOC:      config.Config("DOMAIN_DOC"),
        V:               config.Config("V"),
        CSVPATH:         config.Config("CSVPATH"),
        CSVDOCPATH:      config.Config("CSVDOCPATH"),
        UCSVPATH:        config.Config("UCSVPATH"),
        DINVESCSVPATH:   config.Config("DINVESCSVPATH"),
        DCNVESCSVPATH:   config.Config("DCNVESCSVPATH"),
        D01CSVPATH:      config.Config("D01CSVPATH"),
        D02CSVPATH:      config.Config("D02CSVPATH"),
        SSH_USER:        config.Config("SSH_USER"),
        SSH_PK:          config.Config("SSH_PK"),
        SFTP_HOST:       config.Config("SFTP_HOST"),
        SSH_DOC_USER:    config.Config("SSH_DOC_USER"),
        SSH_DOC_PK:      config.Config("SSH_DOC_PK"),
        MAIL_HOST:       config.Config("MAIL_HOST"),
        MAIL_PORT:       config.Config("MAIL_PORT"),
        MAIL_USERNAME:   config.Config("MAIL_USERNAME"),
        MAIL_PASSWORD:   config.Config("MAIL_PASSWORD"),
        MAIL_REQUIRETLS: config.Config("MAIL_REQUIRETLS"),
        MAIL_SENDER:     config.Config("MAIL_SENDER"),
        MAIL_FROM_NAME:  config.Config("MAIL_FROM_NAME"),
        MAIL_APP_NAME:   config.Config("MAIL_APP_NAME"),
        MAIL_TO_ADDRESS: config.Config("MAIL_TO_ADDRESS"),
        PUSH_NTFY:       config.Config("PUSH_NTFY"),
    }
}

func SetLogger(runLogFile *os.File) {
    multi := zerolog.MultiLevelWriter(os.Stdout, runLogFile)
    Logger = zerolog.New(multi).Level(zerolog.ErrorLevel).With().Timestamp().Caller().Logger()

    iLogger = zerolog.New(os.Stdout).Level(zerolog.DebugLevel).With().Timestamp().Logger()
}

func SetToken(s string) {
    authToken = s
}

func SetTokenDoc(s string) {
    authTokenDoc = s
}

func (o *SFTP) ReConnect() {
    if o.Client != nil {
        o.Client.Close()
        o.Client = nil
    }

    if o.Con != nil {
        o.Con.Close()
        o.Con = nil
    }
    time.Sleep(1 * time.Second)

    con, err := GetSSHCon(o.isDoc)
    if err != nil {
        go SendNtfy(o.isDoc)
        go SendMail(o.isDoc)
    }

    o.Con = con
    if con == nil {
        return
    }

    client, err := sftp.NewClient(con)
    if err != nil {
        if client != nil {
            client.Close()
            client = nil
        }

        if o.Con != nil {
            o.Con.Close()
            o.Con = nil
        }
        LogError(err)
        go SendNtfy(o.isDoc)
        go SendMail(o.isDoc)
    }

    o.Client = client
    if o.Con != nil && o.Client != nil {
        o.failMailSent = false
    }
}

func (o *SFTP) Close() {
    if o.Client != nil {
        o.Client.Close()
    }

    if o.Con != nil {
        o.Con.Close()
    }
}

func SetSSH() {
    if Setting.SFTP_HOST == "" {
        return
    }

    SftpIHP = SFTP{isDoc: false}
    SftpDoc = SFTP{isDoc: true}
    SftpIHP.ReConnect()
    SftpDoc.ReConnect()
}

func CloseSFTP() {
    if Setting.SFTP_HOST == "" {
        return
    }

    SftpIHP.Close()
    SftpDoc.Close()
}

func GetR() *resty.Request {
    return client.R()
}

func GetAuthHeader(isDoc bool) string {
    if isDoc {
        return fmt.Sprintf("Bearer %s", authTokenDoc)
    }

    return fmt.Sprintf("Bearer %s", authToken)
}

func GetValidationErrors(errs validator.ValidationErrors) error {
    if len(errs) > 0 {
        errMsgs := make([]string, 0)
        for _, err := range errs {
            errMsgs = append(errMsgs, fmt.Sprintf(
                "[%s]: '%v' | Needs to implement '%s'",
                err.Field(),
                err.Value(),
                err.Tag(),
            ))
        }

        return &fiber.Error{
            Code:    fiber.ErrBadRequest.Code,
            Message: strings.Join(errMsgs, " and "),
        }
    }

    return nil
}

func Relogin(isDoc bool) int {
    port := Setting.PORT
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/login/token", port)
    if isDoc {
        s = fmt.Sprintf("http://localhost:%s/einvoiceih/login/tokenDoc", port)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, _ := GetR().SetContext(ctx).Get(s)
    return res.StatusCode()
}

func GetBuyerTin(val string, idType string, c fiber.Ctx) (string, int, fiber.Map) {
    port := Setting.PORT
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/common/taxpayersearchtin", port)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := GetR().
        SetContext(ctx).
        SetQueryParam("idType", idType).
        SetQueryParam("idValue", val).
        Get(s)
    r := ""
    var md fiber.Map

    if err != nil {
        return r, res.StatusCode(), md
    }

    if res.StatusCode() != fiber.StatusOK {
        return r, res.StatusCode(), md
    }

    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        return r, res.StatusCode(), md
    }

    if md["data"] != nil {
        data := md["data"].(string)
        bx := []byte(data)
        var mx fiber.Map
        err = json.Unmarshal(bx, &mx)
        if err != nil {
            return r, res.StatusCode(), md
        }

        if mx["tin"] != nil {
            return mx["tin"].(string), res.StatusCode(), md
        }
    }

    return r, res.StatusCode(), md
}

func GetInvoiceRejection(invTypeCode string, einvoiceCode string, portion string) (int, fiber.Map) {
    port := Setting.PORT
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/ihpinvoicerejection", port)
    ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
    defer cancel()
    res, err := GetR().
        SetContext(ctx).
        SetQueryParam("InvoiceTypeCode", invTypeCode).
        SetQueryParam("SourceInvoiceNumber", einvoiceCode).
        SetQueryParam("portion", portion).
        Get(s)
    var md fiber.Map

    if err != nil {
        return fiber.StatusServiceUnavailable, fiber.Map{
            "err": err.Error(),
        }
    }

    if res.StatusCode() == fiber.StatusBadRequest {
        return res.StatusCode(), fiber.Map{
            "status": res.StatusCode(),
        }
    }

    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        body := res.String()
        return res.StatusCode(), fiber.Map{
            "err":  err.Error(),
            "body": body,
        }
    }

    return res.StatusCode(), md
}

func GetInvoiceStatus(invTypeCode string, einvoiceCode string, fname string, portion string) (string, int, fiber.Map) {
    port := Setting.PORT
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/ihpinvoiceversion", port)
    v := getVersion(fname, portion)
    ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
    defer cancel()
    res, err := GetR().
        SetContext(ctx).
        SetQueryParam("InvoiceTypeCode", invTypeCode).
        SetQueryParam("SourceInvoiceNumber", einvoiceCode).
        SetQueryParam("Version", v).
        SetQueryParam("portion", portion).
        Get(s)
    r := ""
    var md fiber.Map
    hasSuccess := false
    hasDuplicate := false
    hasErr := false

    if err != nil {
        return r, fiber.StatusServiceUnavailable, fiber.Map{
            "err": err.Error(),
        }
    }

    if res.StatusCode() == fiber.StatusBadRequest {
        return r, res.StatusCode(), fiber.Map{
            "status": res.StatusCode(),
        }
    }

    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        body := res.String()
        return r, res.StatusCode(), fiber.Map{
            "err":  err.Error(),
            "body": body,
        }
    }

    data, bData := md["data"].([]any)
    if !bData {
        return r, res.StatusCode(), md
    }

    for _, stat := range data {
        ms := stat.(map[string]any)
        if ms["Status"] != nil {
            vs := ms["Status"].(string)
            if vs == "IRBResponseSuccess" {
                hasSuccess = true
            }

            if vs == "Duplicate Invoice Number" {
                hasDuplicate = true
            }

            if vs == "InputDataError" || vs == "IRBResponseFailed" {
                hasErr = true
            }
        }
    }

    if res.StatusCode() == fiber.StatusOK {
        if len(data) > 1 {
            if hasDuplicate && !hasSuccess && !hasErr {
                r = "Duplicate Invoice Number Pending"
                fmt.Printf("\nihpinvoiceversion SourceInvoiceNumber=%s, status=%s\n", einvoiceCode, r)
                return r, res.StatusCode(), md
            }
        }

        if hasSuccess {
            r = "IRBResponseSuccess"
            fmt.Printf("\nihpinvoiceversion SourceInvoiceNumber=%s, status=%s\n", einvoiceCode, r)
            return r, res.StatusCode(), md
        }

        if hasDuplicate {
            r = "Duplicate Invoice Number"
            fmt.Printf("\nihpinvoiceversion SourceInvoiceNumber=%s, status=%s\n", einvoiceCode, r)
            return r, res.StatusCode(), md
        }

        data0 := data[0].(map[string]any)
        if data0["Status"] == nil {
            return r, res.StatusCode(), md
        }

        r = data0["Status"].(string)
        fmt.Printf("\nihpinvoiceversion SourceInvoiceNumber=%s, status=%s\n", einvoiceCode, r)
        return r, res.StatusCode(), md
    } else {
        return r, res.StatusCode(), md
    }
}

func TrimXml(s string) string {
    data := strings.ReplaceAll(s, "\r\n", "")
    data = strings.ReplaceAll(data, "\n", "")
    data = strings.ReplaceAll(data, "          ", "")
    data = strings.ReplaceAll(data, "        ", "")
    data = strings.ReplaceAll(data, "      ", "")
    data = strings.ReplaceAll(data, "    ", "")
    data = strings.ReplaceAll(data, "  ", "")
    data = strings.ReplaceAll(data, "<?xml version=\"1.0\" encoding=\"utf-8\"?>", "")
    return data
}

func GetBase64(s string) string {
    r := b64.StdEncoding.EncodeToString([]byte(s))
    return r
}

func GetSHA256(s string) string {
    h := sha256.New()
    h.Write([]byte(s))
    bs := h.Sum(nil)
    r := fmt.Sprintf("%x", bs)
    return r
}

func GetQrBase64(uuid string, longId string) (string, error) {
    data := ""
    baseUrl := config.Config("BASE_URL")
    url := fmt.Sprintf("https://%s/%s/share/%s", baseUrl, uuid, longId)
    pngdata, err := qrcode.Encode(url, qrcode.Medium, 256)
    if err != nil {
        LogError(err)
        return data, err
    }

    data = b64.StdEncoding.EncodeToString(pngdata)
    return data, nil
}

func GetQrBase64FromUrl(url string) (string, error) {
    data := ""
    pngdata, err := qrcode.Encode(url, qrcode.Medium, 256)
    if err != nil {
        LogError(err)
        return data, err
    }

    data = b64.StdEncoding.EncodeToString(pngdata)
    return data, nil
}

func GetQrImage(s string) ([]byte, error) {
    data, err := b64.StdEncoding.DecodeString(s)
    if err != nil {
        LogError(err)
    }

    return data, err
}

func GetQuote(s string) string {
    if s == "" {
        return s
    }

    return strconv.Quote(s)
}

func GetSSHCon(isDoc bool) (*ssh.Client, error) {
    var con *ssh.Client
    pkfile := Setting.SSH_PK
    user := Setting.SSH_USER
    if isDoc {
        pkfile = Setting.SSH_DOC_PK
        user = Setting.SSH_DOC_USER
    }

    key, err := os.ReadFile(pkfile)
    if err != nil {
        LogError(err)
        return con, err
    }
    signer, err := ssh.ParsePrivateKey(key)
    if err != nil {
        LogError(err)
        return con, err
    }

    config := ssh.ClientConfig{
        User: user,
        Auth: []ssh.AuthMethod{
            ssh.PublicKeys(signer),
        },
        HostKeyCallback: ssh.InsecureIgnoreHostKey(),
    }
    con, err = ssh.Dial("tcp", fmt.Sprintf("%s:%d", Setting.SFTP_HOST, 22), &config)
    if err != nil {
        LogError(err)
    }

    return con, err
}

func GetCSVPath(isDoc bool) string {
    path := Setting.CSVPATH
    if isDoc {
        path = Setting.CSVDOCPATH
    }

    return path
}

func GetFtpPath(isDoc bool, fname string) string {
    path := Setting.DCNVESCSVPATH
    if isDoc {
        path = Setting.D02CSVPATH
    }

    if !strings.Contains(fname, "CNVES") {
        path = Setting.DINVESCSVPATH
        if isDoc {
            path = Setting.D01CSVPATH
        }
    }

    return path
}

func UploadToFtp(fname string, isDoc bool, client *sftp.Client) (string, error) {
    path := GetCSVPath(isDoc)
    fsrc := fmt.Sprintf(`%s\%s`, path, fname)
    localFile, err := os.Open(fsrc)
    if err != nil {
        LogError(err)
        return fsrc, err
    }

    defer localFile.Close()

    dpath := GetFtpPath(isDoc, fname)
    fdest := fmt.Sprintf("%s/%s", dpath, fname)
    remoteFile, err := client.Create(fdest)
    if err != nil {
        LogError(err)
        return fsrc, err
    }

    defer remoteFile.Close()

    _, err = io.Copy(remoteFile, localFile)
    if err != nil {
        LogError(err)
        return fsrc, err
    }

    return fsrc, nil
}

func GetLHDNErrors(md fiber.Map) string {
    s := ""
    ls := make([]string, 0)
    errorDetails, b := md["errorDetails"].(map[string]any)
    if b {
        if errorDetails["validationSteps"] != nil {
            validationSteps := errorDetails["validationSteps"].([]any)
            for _, validationStep := range validationSteps {
                vs := validationStep.(map[string]any)
                vstat := vs["status"].(string)
                if vstat == "Invalid" {
                    verror := vs["error"].(map[string]any)
                    verrorError := verror["error"].(string)
                    verrorInnerError := verror["innerError"].([]any)
                    for _, errorInnerError := range verrorInnerError {
                        innerError := errorInnerError.(map[string]any)
                        ie := innerError["error"].(string)
                        se := fmt.Sprintf("%s - %s", verrorError, ie)
                        ls = append(ls, se)
                    }
                }
            }
        }

        if errorDetails["errorHtml"] != nil {
            se := errorDetails["errorHtml"].(string)
            ls = append(ls, se)
        }

        if errorDetails["error"] != nil {
            verror := errorDetails["error"].(map[string]any)
            verrorDetails := verror["details"].([]any)
            for _, verrorDetail := range verrorDetails {
                me := verrorDetail.(map[string]any)
                ic := me["code"].(string)
                ie := me["message"].(string)
                se := fmt.Sprintf("%s - %s", ic, ie)
                ls = append(ls, se)
            }
        }
    } else {
        errorDetails := md["errorDetails"].([]any)
        if len(errorDetails) > 0 {
            errorDetail := errorDetails[0].(map[string]any)
            verror := errorDetail["error"].(map[string]any)
            verrorMessage := verror["message"].(string)
            verrorDetails := verror["details"].([]any)
            for _, verrorDetail := range verrorDetails {
                me := verrorDetail.(map[string]any)
                ie := me["message"].(string)
                se := fmt.Sprintf("%s - %s", verrorMessage, ie)
                ls = append(ls, se)
            }
        }
    }

    s = strings.Join(ls, "|")
    if len(s) > 1000 {
        s = s[:1000]
    }

    return s
}

func GetETLErrors(lm []any) string {
    s := ""
    le := make([]string, 0)
    md := lm[0].(map[string]any)
    InvoiceTypeCode := md["InvoiceTypeCode"].(string)
    InvoiceDate := md["InvoiceDate"].(string)
    BuyerName := md["BuyerName"].(string)
    BuyerCategory := md["BuyerCategory"].(string)
    BuyersTIN := md["BuyersTIN"].(string)
    BuyerAddressLine0 := md["BuyerAddressLine0"].(string)
    BuyerCityName := md["BuyerCityName"].(string)
    BuyersState := md["BuyersState"].(string)
    BuyerCountry := md["BuyerCountry"].(string)
    // CustomerInvoicecode := md["CustomerInvoicecode"].(string)
    EInvoiceNumber, bEInvoiceNumber := md["EInvoiceNumber"].(string)
    CurrencyCode := md["CurrencyCode"].(string)
    UnitPrice := md["UnitPrice"].(string)
    SubTotal := md["SubTotal"].(string)
    ProductDescription := md["ProductDescription"].(string)
    BuyerTelephone := md["BuyerTelephone"].(string)
    BuyerBRNNumber := md["BuyerBRNNumber"].(string)
    InvoiceUUID, bInvoiceUUID := md["InvoiceUUID"].(string)
    InvoiceDocumentReference, bInvoiceDocumentReference := md["InvoiceDocumentReference"].(string)

    ls := []string{
        InvoiceTypeCode, InvoiceDate, BuyerName, BuyerCategory, BuyersTIN,
        BuyerAddressLine0, BuyerCityName, BuyersState, BuyerCountry,
        CurrencyCode, UnitPrice, SubTotal, ProductDescription,
        BuyerTelephone, BuyerBRNNumber,
    }

    ln := []string{
        "InvoiceTypeCode", "InvoiceDate", "BuyerName", "BuyerCategory", "BuyersTIN",
        "BuyerAddressLine0", "BuyerCityName", "BuyersState", "BuyerCountry",
        "CurrencyCode", "UnitPrice", "SubTotal", "ProductDescription",
        "BuyerTelephone", "BuyerBRNNumber",
    }

    if bEInvoiceNumber {
        ls = append(ls, EInvoiceNumber)
        ln = append(ln, "EInvoiceNumber")
    }

    if bInvoiceUUID {
        ls = append(ls, InvoiceUUID)
        ln = append(ln, "InvoiceUUID")
    }

    if bInvoiceDocumentReference {
        ls = append(ls, InvoiceDocumentReference)
        ln = append(ln, "InvoiceDocumentReference")
    }

    for i, v := range ls {
        if v != "Success" {
            c := fmt.Sprintf("%s:%s", ln[i], v)
            le = append(le, c)
        }
    }

    s = strings.Join(le, "|")
    if len(s) > 1000 {
        s = s[:1000]
    }

    return s
}

func SendMail(isDoc bool) {
    if SftpIHP.failMailSent && !isDoc {
        return
    }

    if SftpDoc.failMailSent && isDoc {
        return
    }

    if Setting.MAIL_HOST == "" {
        return
    }

    pt := "Hospital"
    if isDoc {
        pt = "Doctor"
    }

    port, _ := strconv.Atoi(Setting.MAIL_PORT)
    d := gomail.NewDialer(Setting.MAIL_HOST, port, Setting.MAIL_USERNAME, Setting.MAIL_PASSWORD)
    d.TLSConfig = &tls.Config{InsecureSkipVerify: true}
    d.SSL = false
    to := strings.Split(Setting.MAIL_TO_ADDRESS, ",")

    m := gomail.NewMessage()
    m.SetHeader("From", Setting.MAIL_SENDER)
    m.SetHeader("To", to...)
    m.SetHeader("Subject", fmt.Sprintf("%s SFTP Failed (%s)", Setting.MAIL_APP_NAME, pt))
    m.SetBody("text/html", fmt.Sprintf("%s SFTP has Failed (%s)", Setting.MAIL_APP_NAME, pt))

    if err := d.DialAndSend(m); err != nil {
        if !isDoc {
            SftpIHP.failMailSent = false
        } else {
            SftpDoc.failMailSent = false
        }
        LogError(err)
    } else {
        if !isDoc {
            SftpIHP.failMailSent = true
        } else {
            SftpDoc.failMailSent = true
        }
    }
}

func SendMailPendingUpload(n int) {
    if Setting.MAIL_HOST == "" {
        return
    }

    if n < 10 {
        return
    }

    port, _ := strconv.Atoi(Setting.MAIL_PORT)
    d := gomail.NewDialer(Setting.MAIL_HOST, port, Setting.MAIL_USERNAME, Setting.MAIL_PASSWORD)
    d.TLSConfig = &tls.Config{InsecureSkipVerify: true}
    d.SSL = false
    to := strings.Split(Setting.MAIL_TO_ADDRESS, ",")

    m := gomail.NewMessage()
    m.SetHeader("From", Setting.MAIL_SENDER)
    m.SetHeader("To", to...)
    m.SetHeader("Subject", fmt.Sprintf("%s (%d csv pending to be uploaded)", Setting.MAIL_APP_NAME, n))
    m.SetBody("text/html", fmt.Sprintf("There are %d csv pending to be uploaded", n))

    if err := d.DialAndSend(m); err != nil {
        LogError(err)
    }
}

func SendNtfy(isDoc bool) {
    pt := "Hospital"
    if isDoc {
        pt = "Doctor"
    }

    s := fmt.Sprintf("%s SFTP Failed (%s)", Setting.MAIL_APP_NAME, pt)
    url := fmt.Sprintf("https://ntfy.sh/%s", Setting.PUSH_NTFY)
    _, _ = GetR().SetHeader("Content-Type", "text/plain").SetBody(s).Post(url)
}

func SendNtfyPendingUpload(n int) {
    if n < 10 {
        return
    }

    s := fmt.Sprintf("%s (%d csv pending to be uploaded)", Setting.MAIL_APP_NAME, n)
    url := fmt.Sprintf("https://ntfy.sh/%s", Setting.PUSH_NTFY)
    _, _ = GetR().SetHeader("Content-Type", "text/plain").SetBody(s).Post(url)
}

func getVersion(fname string, portion string) string {
    s := "v0"
    ls := strings.Split(fname, "_")
    if portion != "doctor" {
        if len(ls) >= 3 {
            s = ls[2]
        }
    } else {
        if len(ls) >= 5 {
            s = ls[4]
        }
    }

    return s
}

func CatchPanic(funcName string) {
    if err := recover(); err != nil {
        LogError(fmt.Errorf("recovered from panic -%s:%v", funcName, err))
    }
}

func LogError(err error) {
    if strings.Contains(err.Error(), "The process cannot access the file because it is being used by another process") ||
        strings.Contains(err.Error(), "The system cannot find the file specified") {
        return
    }

    ex := tracerr.Wrap(err)
    Logger.Err(err).Msg(tracerr.Sprint(ex))
}

func LogInfo(s string) {
    iLogger.Info().Msg(s)
}
