package model

type LoginDto struct {
    LoginId  string `json:"loginId" validate:"required,min=1"`
    Password string `json:"password" validate:"required,min=1"`
    Domain   string `json:"domain" validate:"required,min=1"`
}

type Setting struct {
    DB_URL          string
    DB_PORT         string
    DB_SERVER       string
    DB_SERVICE      string
    DB_USER         string
    DB_PASSWORD     string
    PORT            string
    API_BASE_URL    string
    LOGIN_ID        string
    PASSWORD        string
    DOMAIN          string
    LOGIN_ID_DOC    string
    PASSWORD_DOC    string
    DOMAIN_DOC      string
    V               string
    CSVPATH         string
    CSVDOCPATH      string
    UCSVPATH        string
    DINVESCSVPATH   string
    DCNVESCSVPATH   string
    D01CSVPATH      string
    D02CSVPATH      string
    SSH_USER        string
    SSH_PK          string
    SFTP_HOST       string
    SSH_DOC_USER    string
    SSH_DOC_PK      string
    MAIL_HOST       string
    MAIL_PORT       string
    MAIL_USERNAME   string
    MAIL_PASSWORD   string
    MAIL_REQUIRETLS string
    MAIL_SENDER     string
    MAIL_FROM_NAME  string
    MAIL_APP_NAME   string
    MAIL_TO_ADDRESS string
    PUSH_NTFY       string
}
