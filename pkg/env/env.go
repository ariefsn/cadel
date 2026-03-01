package env

import (
	"fmt"
	"os"
	"strconv"

	"github.com/ariefsn/cadel/pkg/logger"
	"github.com/joho/godotenv"
)

type EnvApp struct {
	Name string
	Host string
	Port string
}

type EnvUrls struct {
	Surat string
}

type EnvEmail struct {
	Sender string
	Alias  string
}

type Env struct {
	App                     EnvApp
	Mode                    string
	Jwt                     EnvJwt
	Urls                    EnvUrls
	SentryDSN               string
	ResetPasswordCodeExpiry int
	Email                   EnvEmail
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
			Port: fromEnv("APP_PORT", "8080").String(),
		},
		Mode: fromEnv("MODE", "DEV").String(),
		Jwt: EnvJwt{
			Secret: fromEnv("JWT_SECRET").String(),
			Expiry: fromEnv("JWT_EXPIRY", 300).Int(),
		},
		Urls: EnvUrls{
			Surat: fromEnv("URL_SURAT").String(),
		},
		SentryDSN: fromEnv("SENTRY_DSN").String(),
		Email: EnvEmail{
			Sender: fromEnv("EMAIL_SENDER").String(),
			Alias:  fromEnv("EMAIL_ALIAS").String(),
		},
		ResetPasswordCodeExpiry: fromEnv("RESET_PASSWORD_CODE_EXPIRY", 30).Int(),
	}
}

func GetEnv() *Env {
	if _env == nil {
		InitEnv()
	}

	return _env
}
