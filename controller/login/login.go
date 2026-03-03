package login

import (
    "context"
    "einvoiceih/utils"
    "encoding/json"
    "fmt"
    "time"

    "github.com/gofiber/fiber/v3"
)

// LoginApi
//
// @Tags Login
// @Accept json
// @Produce json
// @Success 200
// @Router /login/token [get]
func LoginApi(c fiber.Ctx) error {
    md := fiber.Map{
        "loginId":  utils.Setting.LOGIN_ID,
        "password": utils.Setting.PASSWORD,
        "domain":   utils.Setting.DOMAIN,
    }

    url := fmt.Sprintf("%s/Integration/api/%s/IHP/IHPLogin", utils.Setting.API_BASE_URL, utils.Setting.V)
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderContentType, fiber.MIMEApplicationJSON).
        SetBody(md).
        Post(url)

    if err != nil {
        fmt.Println("---LoginApi---")
        fmt.Println(err)
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    var mx fiber.Map
    err = json.Unmarshal(res.Body(), &mx)
    if err != nil {
        s := res.String()
        fmt.Println("---LoginApi---")
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err":  err.Error(),
            "body": s,
        })
    }

    if res.StatusCode() != fiber.StatusOK {
        return c.Status(res.StatusCode()).JSON(mx)
    }

    if mx["data"] != nil {
        data := mx["data"].(map[string]any)
        if data["token"] != nil {
            utils.SetToken(data["token"].(string))
        }
    }

    return c.JSON(mx)
}

// LoginDocApi
//
// @Tags Login
// @Accept json
// @Produce json
// @Success 200
// @Router /login/tokenDoc [get]
func LoginDocApi(c fiber.Ctx) error {
    md := fiber.Map{
        "loginId":  utils.Setting.LOGIN_ID_DOC,
        "password": utils.Setting.PASSWORD_DOC,
        "domain":   utils.Setting.DOMAIN_DOC,
    }

    url := fmt.Sprintf("%s/Integration/api/%s/IHH/IHHLogin", utils.Setting.API_BASE_URL, utils.Setting.V)
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    res, err := utils.GetR().
        SetContext(ctx).
        SetHeader(fiber.HeaderContentType, fiber.MIMEApplicationJSON).
        SetBody(md).
        Post(url)

    if err != nil {
        fmt.Println("---LoginDocApi---")
        fmt.Println(err)
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err": err.Error(),
        })
    }

    var mx fiber.Map
    err = json.Unmarshal(res.Body(), &mx)
    if err != nil {
        s := res.String()
        fmt.Println("---LoginDocApi---")
        return c.Status(res.StatusCode()).JSON(fiber.Map{
            "err":  err.Error(),
            "body": s,
        })
    }

    if res.StatusCode() != fiber.StatusOK {
        return c.Status(res.StatusCode()).JSON(mx)
    }

    if mx["data"] != nil {
        data := mx["data"].(map[string]any)
        if data["token"] != nil {
            utils.SetTokenDoc(data["token"].(string))
        }
    }

    return c.JSON(mx)
}
