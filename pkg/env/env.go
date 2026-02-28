package env

import (
	"fmt"
	"os"
	"strconv"

	"github.com/ariefsn/cadel/pkg/logger"
	"github.com/joho/godotenv"
)

type EnvCloud struct {
	AccountID       string
	AccessKeyId     string
	AccessKeySecret string
	BucketName      string
	Region          string
	Endpoint        string
}

type EnvApp struct {
	Name string
	Host string
	Port string
}

type EnvDb struct {
	ConnectionString string
	Db               string
	DbIndex          int
}

type EnvUrls struct {
	Client    string
	Origin    string
	Aladhan   string
	GoogleMap string
	Surat     string
	Nats      string
}

type EnvApiKeys struct {
	GoogleMap string
}

type EnvTerkirim struct {
	ApiKey         string
	EmailSender    string
	EmailAlias     string
	WhatsappSender string
}

type Env struct {
	App                     EnvApp
	Debug                   bool
	Mode                    string
	Mongo                   EnvDb
	Redis                   EnvDb
	Jwt                     EnvJwt
	ApiKeys                 EnvApiKeys
	Urls                    EnvUrls
	Terkirim                EnvTerkirim
	SignInAttemp            int
	SignUpCodeExpiry        int
	SignUpVerificationPath  string
	ResetPasswordCodeExpiry int
	ResetPasswordPath       string
	SentryDSN               string
	CloudFlare              EnvCloud
	TemplatesDir            string
}

type EnvJwt struct {
	Secret string
	Expiry int
}

type envValue struct {
	value    string
	fallback interface{}
}

func (e envValue) String() string {
	if e.value == "" && e.fallback != nil {
		return fmt.Sprintf("%s", e.fallback)
	}
	return e.value
}

func (e envValue) Int() int {
	if e.value == "" && e.fallback != nil {
		return e.fallback.(int)
	}
	v, err := strconv.Atoi(e.value)
	if err != nil {
		logger.Error(err)
	}
	return v
}

func (e envValue) Bool() bool {
	if e.value == "" {
		return false
	}

	v, err := strconv.ParseBool(e.value)
	if err != nil {
		logger.Error(err)
	}
	return v
}

var _env *Env

func fromEnv(key string, fallback ...interface{}) envValue {
	var fb interface{}
	if len(fallback) > 0 {
		fb = fallback[0]
	}
	return envValue{
		value:    os.Getenv(key),
		fallback: fb,
	}
}

func InitEnv(envFile ...string) {
	err := godotenv.Load(envFile...)
	if err != nil {
		logger.Warning(err.Error())
	}
	_env = &Env{
		App: EnvApp{
			Name: fromEnv("APP_NAME", "APP").String(),
			Host: fromEnv("APP_HOST", "0.0.0.0").String(),
			Port: fromEnv("APP_PORT", "6001").String(),
		},
		Debug: fromEnv("DEBUG", true).Bool(),
		Mode:  fromEnv("MODE", "DEBUG").String(),
		Mongo: EnvDb{
			ConnectionString: fromEnv("MONGO_CONNECTION_STRING").String(),
			Db:               fromEnv("MONGO_DB").String(),
		},
		Redis: EnvDb{
			ConnectionString: fromEnv("REDIS_CONNECTION_STRING").String(),
			DbIndex:          fromEnv("REDIS_DB").Int(),
		},
		Jwt: EnvJwt{
			Secret: fromEnv("JWT_SECRET").String(),
			Expiry: fromEnv("JWT_EXPIRY", 300).Int(),
		},
		ApiKeys: EnvApiKeys{
			GoogleMap: fromEnv("GOOGLE_MAP_KEY").String(),
		},
		Terkirim: EnvTerkirim{
			ApiKey:         fromEnv("TERKIRIM_API_KEY").String(),
			EmailSender:    fromEnv("TERKIRIM_EMAIL_SENDER").String(),
			EmailAlias:     fromEnv("TERKIRIM_EMAIL_SENDER_NAME", "Notification").String(),
			WhatsappSender: fromEnv("TERKIRIM_WHATSAPP_SENDER").String(),
		},
		Urls: EnvUrls{
			Client:    fromEnv("URL_CLIENT").String(),
			Origin:    fromEnv("URL_ORIGIN").String(),
			Aladhan:   fromEnv("URL_ALADHAN").String(),
			GoogleMap: fromEnv("URL_GOOGLE_MAP").String(),
			Surat:     fromEnv("URL_SURAT").String(),
			Nats:      fromEnv("URL_NATS").String(),
		},
		SignInAttemp:            fromEnv("SIGNIN_ATTEMP", 0).Int(),
		SignUpCodeExpiry:        fromEnv("SIGNUP_CODE_EXPIRY", 15).Int(),
		SignUpVerificationPath:  fromEnv("SIGNUP_VERIFICATION_PATH").String(),
		ResetPasswordCodeExpiry: fromEnv("RESET_PASSWORD_CODE_EXPIRY", 15).Int(),
		ResetPasswordPath:       fromEnv("RESET_PASSWORD_PATH").String(),
		SentryDSN:               fromEnv("SENTRY_DSN").String(),
		TemplatesDir:            fromEnv("TEMPLATES_DIR", "./pkg/templates").String(),
		CloudFlare: EnvCloud{
			AccountID:       fromEnv("CLOUDFLARE_ACCOUNT_ID").String(),
			AccessKeyId:     fromEnv("CLOUDFLARE_ACCESS_KEY_ID").String(),
			AccessKeySecret: fromEnv("CLOUDFLARE_ACCESS_KEY_SECRET").String(),
			BucketName:      fromEnv("CLOUDFLARE_BUCKET_NAME").String(),
			Region:          fromEnv("CLOUDFLARE_REGION", "auto").String(),
			Endpoint:        fromEnv("CLOUDFLARE_ENDPOINT").String(),
		},
	}
}

func GetEnv() *Env {
	if _env == nil {
		InitEnv()
	}

	return _env
}
