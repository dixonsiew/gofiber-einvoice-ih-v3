package cron

import (
    "context"
    "einvoiceih/utils"
    "errors"
    "fmt"
    "sync"
    "time"

    "github.com/go-co-op/gocron/v2"
)

var (
    CronStatus     string
    CronTask       gocron.Scheduler
    port           string
    mGen           sync.Mutex
    mUpload        sync.Mutex
    mChecks        sync.Mutex
    mSummary       sync.Mutex
    mDetails       sync.Mutex
    m400           sync.Mutex
    x72            sync.Mutex
    m72            sync.Mutex
    mPendingUpload sync.Mutex
)

func CatchPanic(funcName string) {
    if err := recover(); err != nil {
        utils.LogInfo(fmt.Sprintf("recovered from panic -%s", funcName))
    }
}

func SetupCron(port string) {
    InitCronCsv(port)
}

func InitCronCsv(p string) {
    port = p
    s, _ := gocron.NewScheduler()
    _, _ = s.NewJob(
        gocron.DurationJob(12*time.Minute),
        gocron.NewTask(func() {
            defer CatchPanic("GetToken-GetTokenDoc")
            GetToken()
            GetTokenDoc()
        }),
    )
    _, _ = s.NewJob(
        gocron.DurationJob(10*time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoiceCsv")
            DoInvoiceCsv()
        }),
    )
    _, _ = s.NewJob(
        gocron.DurationJob(2*time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoScanCsv")
            DoScanCsv()
        }),
    )
    /* _, _ = s.NewJob(
        gocron.DurationJob(5 * time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoScanDocCsv")
            DoScanDocCsv(port)
        }),
    ) */
    _, _ = s.NewJob(
        gocron.DurationJob(3*time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoiceRejection")
            DoInvoiceRejection()
        }),
    )
    _, _ = s.NewJob(
        gocron.DurationJob(5*time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoiceSummary")
            DoInvoiceSummary()
        }),
    )
    _, _ = s.NewJob(
        gocron.DurationJob(2*time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoiceDetails")
            DoInvoiceDetails()
        }),
    )
    _, _ = s.NewJob(
        gocron.DurationJob(2*time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoice400")
            DoInvoice400()
        }),
    )
    /* _, _ = s.NewJob(
        gocron.DurationJob(2 * time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoiceX72")
            DoInvoiceX72(port)
        }),
    ) */
    _, _ = s.NewJob(
        gocron.DailyJob(
            1,
            gocron.NewAtTimes(
                gocron.NewAtTime(23, 30, 0),
            ),
        ),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoice72")
            DoInvoice72()
        }),
    )
    _, _ = s.NewJob(
        gocron.DurationJob(1*time.Hour),
        gocron.NewTask(func() {
            defer CatchPanic("DoCheckPendingUpload")
            DoCheckPendingUpload()
        }),
    )

    CronTask = s
    StartCronCsv()
}

/* func RunTask(port string) {
    t1 := func() {
        defer CatchPanic("GetToken")
        for CronStatus == "RUNNING" {
            GetToken(port)
            GetTokenDoc(port)
            time.Sleep(12 * time.Minute)
        }
    }

    t2 := func() {
        defer CatchPanic("DoInvoiceCsv")
        for CronStatus == "RUNNING" {
            DoInvoiceCsv(port)
            time.Sleep(10 * time.Second)
        }
    }

    t3 := func() {
        defer CatchPanic("DoScanCsv")
        for CronStatus == "RUNNING" {
            DoScanCsv(port)
            time.Sleep(2 * time.Second)
        }
    }

    t4 := func() {
        defer CatchPanic("DoScanDocCsv")
        for CronStatus == "RUNNING" {
            DoScanDocCsv(port)
            time.Sleep(5 * time.Second)
        }
    }

    t5 := func() {
        defer CatchPanic("DoInvoiceRejection")
        for CronStatus == "RUNNING" {
            DoInvoiceRejection(port)
            time.Sleep(3 * time.Second)
        }
    }

    t6 := func() {
        defer CatchPanic("DoInvoiceSummary")
        for CronStatus == "RUNNING" {
            DoInvoiceSummary(port)
            time.Sleep(2 * time.Second)
        }
    }

    t7 := func() {
        defer CatchPanic("DoInvoiceDetails")
        for CronStatus == "RUNNING" {
            DoInvoiceDetails(port)
            time.Sleep(2 * time.Second)
        }
    }

    t8 := func() {
        defer CatchPanic("DoInvoice400")
        for CronStatus == "RUNNING" {
            DoInvoice400(port)
            time.Sleep(2 * time.Second)
        }
    }

    t9 := func() {
        defer CatchPanic("DoInvoiceX72")
        for CronStatus == "RUNNING" {
            DoInvoiceX72(port)
            time.Sleep(2 * time.Second)
        }
    }

    go t1()
    go t2()
    go t3()
    go t4()
    go t5()
    go t6()
    go t7()
    go t8()
    go t9()
} */

func StartCronCsv() {
    CronStatus = "RUNNING"
    CronTask.Start()
}

func StopCronCsv() {
    if CronTask != nil {
        CronTask.StopJobs()
    }

    CronStatus = "STOP"
}

func ShutdownCron() {
    if CronTask != nil {
        CronTask.Shutdown()
    }
}

func GetToken() {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/login/token", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func GetTokenDoc() {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/login/tokenDoc", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func DoInvoiceCsv() {
    mGen.Lock()
    defer mGen.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/csv", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func DoScanCsv() {
    if utils.Setting.SFTP_HOST == "" {
        return
    }

    UploadCsv()
}

/* func DoScanDocCsv(port string) {
    if utils.Setting.SFTP_HOST == "" {
        return
    }

    root := utils.Setting.CSVDOCPATH
    filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }

        if !info.IsDir() {
            utils.LogInfo(info.Name())
            UploadDocCsv(port, info.Name(), "doctor")
            return filepath.SkipDir
        }

        return nil
    })
} */

func UploadCsv() {
    mUpload.Lock()
    defer mUpload.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/upload", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

/* func UploadDocCsv(port string, fs string, portion string) {
    mUploadDoc.Lock()
    defer mUploadDoc.Unlock()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/upload", port)
    cli := &http.Client{}
    req, err := http.NewRequest("GET", s, nil)
    if err != nil {
        return
    }

    q := req.URL.Query()
    q.Add("portion", portion)
    q.Add("file", fs)
    req.URL.RawQuery = q.Encode()

    res, err := cli.Do(req)
    if err != nil {
        return
    }

    defer res.Body.Close()
} */

func DoInvoiceRejection() {
    mChecks.Lock()
    defer mChecks.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/csv/rejection", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func DoInvoiceSummary() {
    mSummary.Lock()
    defer mSummary.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/csv/summary", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func DoInvoiceDetails() {
    mDetails.Lock()
    defer mDetails.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/csv/details", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func DoInvoice400() {
    m400.Lock()
    defer m400.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/csv/e400", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func DoInvoiceX72() {
    x72.Lock()
    defer x72.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/csv/x72", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func DoInvoice72() {
    m72.Lock()
    defer m72.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/csv/72hr", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}

func DoCheckPendingUpload() {
    mPendingUpload.Lock()
    defer mPendingUpload.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoiceih/invoice/pending/upload", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        if errors.Is(err, context.DeadlineExceeded) {

        }
    }
}
