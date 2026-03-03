package common

import (
    "bufio"
    "context"
    "crypto/tls"
    "einvoiceih/config"
    "io"
    "os"
    "strconv"
    "time"

    "einvoiceih/cron"
    "einvoiceih/utils"
    "encoding/csv"
    "encoding/json"
    "fmt"

    "github.com/gofiber/fiber/v3"
    "github.com/pkg/sftp"
    "golang.org/x/crypto/ssh"
    "gopkg.in/gomail.v2"
)

// GetTaxPayerTin
//
// @Tags Common
// @Produce json
// @Param idType query string true  "idType" default(NRIC)
// @Param idValue query string true "idValue"
// @Success 200
// @Router /common/taxpayersearchtin [get]
func GetTaxPayerTin(c fiber.Ctx) error {
    url := fmt.Sprintf("%s/Integration/api/%s/IHP/TaxpayerSearchTIN", utils.Setting.API_BASE_URL, utils.Setting.V)
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderAuthorization, utils.GetAuthHeader(false)).
        SetQueryParam("idType", c.Query("idType")).
        SetQueryParam("idValue", c.Query("idValue")).
        Get(url)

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
        return c.Status(res.StatusCode()).JSON(md)
    }

    return c.Status(res.StatusCode()).JSON(md)
}

// StartCron
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/cron/start [get]
func StartCron(c fiber.Ctx) error {
    cron.StartCronCsv()
    return c.JSON(fiber.Map{
        "status": cron.CronStatus,
    })
}

// StopCron
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/cron/stop [get]
func StopCron(c fiber.Ctx) error {
    cron.StopCronCsv()
    return c.JSON(fiber.Map{
        "status": cron.CronStatus,
    })
}

// CronStat
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/cron/stat [get]
func CronStat(c fiber.Ctx) error {
    return c.JSON(fiber.Map{
        "status": cron.CronStatus,
    })
}

// TestUpload
//
// @Tags Common
// @Produce json
// @Param file query string true  "file"
// @Success 200
// @Router /common/upload [get]
func TestUpload(c fiber.Ctx) error {
    host := "192.168.68.52"
    port := 22
    user := "tester"
    password := "password"

    config := ssh.ClientConfig{
        User: user,
        Auth: []ssh.AuthMethod{
            ssh.Password(password),
        },
        HostKeyCallback: ssh.InsecureIgnoreHostKey(),
    }
    conn, err := ssh.Dial("tcp", fmt.Sprintf("%s:%d", host, port), &config)
    if err != nil {
        fmt.Println("Failed to dial")
        return c.Status(500).JSON(fiber.Map{
            "err": err,
        })
    }

    defer conn.Close()

    client, err := sftp.NewClient(conn)
    if err != nil {
        fmt.Println("Failed to create SFTP client")
        return c.Status(500).JSON(fiber.Map{
            "err": err,
        })
    }

    defer client.Close()

    fname := c.Query("file")
    fp, err := uploadToFtp(fname, client)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err,
        })
    }

    err = os.Remove(fp)
    if err != nil {
        fmt.Println("Failed to remove file")
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err,
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "status": 1,
    })
}

func uploadToFtp(fname string, client *sftp.Client) (string, error) {
    path := utils.Setting.CSVPATH
    fp := fmt.Sprintf("%s\\%s", path, fname)
    localFile, err := os.Open(fp)
    if err != nil {
        fmt.Println("Failed to open local file")
        return fp, err
    }

    remoteFile, err := client.Create(fname)
    if err != nil {
        fmt.Println("Failed to create remote file")
        return fp, err
    }

    defer remoteFile.Close()

    _, err = io.Copy(remoteFile, localFile)
    if err != nil {
        fmt.Println("Failed to upload file")
        return fp, err
    }

    defer localFile.Close()
    return fp, nil
}

func TestCsv(c fiber.Ctx) error {
    path := config.Config("CSVPATH")
    file2, err := os.Create(fmt.Sprintf("%s\\data1.csv", path))
    if err != nil {
        panic(err)
    }

    defer file2.Close()

    bufioWriter := bufio.NewWriter(file2)
    csvWriter := csv.NewWriter(bufioWriter)

    data1 := [][]string{
        {"Alice", "25", "Female"},
        {"Bob", "30", "Male"},
        {"Charlie", "35", "Male"},
    }

    for _, row := range data1 {
        csvWriter.Write(row)
    }

    csvWriter.Flush()
    bufioWriter.Flush()

    return c.JSON(fiber.Map{
        "status": 1,
    })
}

// TestSSH
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/ssh/ihp [get]
func TestSSH(c fiber.Ctx) error {
    con, err := utils.GetSSHCon(false)
    if err != nil {
        go utils.SendNtfy(false)
        go utils.SendMail(false)
        utils.LogError(err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err":    err,
            "status": "ssh failed",
        })
    }

    defer con.Close()

    client, err := sftp.NewClient(con)
    if err != nil {
        go utils.SendNtfy(false)
        go utils.SendMail(false)
        utils.LogError(err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err":    err,
            "status": "sftp failed",
        })
    }

    defer client.Close()

    return c.JSON(fiber.Map{
        "status": 1,
    })
}

// TestSSHDoc
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/ssh/doc [get]
func TestSSHDoc(c fiber.Ctx) error {
    con, err := utils.GetSSHCon(true)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err,
        })
    }

    defer con.Close()

    client, err := sftp.NewClient(con)
    if err != nil {
        utils.LogError(err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "err": err,
        })
    }

    defer client.Close()

    return c.JSON(fiber.Map{
        "status": 1,
    })
}

// TestMail
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/test/mail [get]
func TestMail(c fiber.Ctx) error {
    port, _ := strconv.Atoi(utils.Setting.MAIL_PORT)
    d := gomail.NewDialer(utils.Setting.MAIL_HOST, port, utils.Setting.MAIL_USERNAME, utils.Setting.MAIL_PASSWORD)
    d.TLSConfig = &tls.Config{InsecureSkipVerify: true}
    d.SSL = false

    m := gomail.NewMessage()
    m.SetHeader("From", utils.Setting.MAIL_SENDER)
    m.SetHeader("To", utils.Setting.MAIL_TO_ADDRESS)
    m.SetHeader("Subject", "EInvoice SFTP Failed")
    m.SetBody("text/html", "EInvoice SFTP has Failed")

    go func() {
        if err := d.DialAndSend(m); err != nil {
            utils.LogInfo(err.Error())
        }
    }()

    return c.JSON(fiber.Map{
        "status": 1,
    })
}

// TestNtfy
//
// @Tags Common
// @Produce json
// @Success 200
// @Router /common/test/ntfy [get]
func TestNtfy(c fiber.Ctx) error {
    go utils.SendNtfy(false)
    return c.JSON(fiber.Map{
        "status": 1,
    })
}
