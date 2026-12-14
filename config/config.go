package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

type Logger struct {
	Level   string `validate:"oneof=debug info warn error"`
	Format  string `validate:"oneof=json text styled"`
	Verbose bool
}

type Settings struct {
	DatabaseURL string
	HTTP        struct {
		Addr   string
		Router struct {
			Paging struct {
				DefaultLimit int `validate:"min=1,max=100"`
			}
		}
	}
	Logger Logger
}

var validate = validator.New()

func Load(path string) (Settings, error) {
	var s Settings
	v := viper.New()
	v.SetConfigFile(path)
	v.SetDefault("http.addr", "127.0.0.1:9202")
	v.SetDefault("http.router.paging.defaultLimit", 20)
	v.SetDefault("logger.level", "info")
	v.SetDefault("logger.format", "json")
	v.SetDefault("logger.verbose", false)
	for key, env := range map[string]string{
		"databaseURL":                     "DATABASE_URL",
		"http.addr":                       "HTTP_ADDR",
		"http.router.paging.defaultLimit": "HTTP_DEFAULT_LIMIT",
		"logger.level":                    "LOGGER_LEVEL",
		"logger.format":                   "LOGGER_FORMAT",
		"logger.verbose":                  "LOGGER_VERBOSE",
	} {
		if err := v.BindEnv(key, env); err != nil {
			return s, err
		}
	}
	if err := v.ReadInConfig(); err != nil {
		return s, errors.New("Cannot read configuration file: " + path)
	}
	if err := v.UnmarshalExact(&s); err != nil {
		return s, errors.New("Unknown or invalid configuration field")
	}
	if err := validate.Struct(s); err != nil {
		return s, fmt.Errorf("Invalid settings: %w", err)
	}
	_, port, err := net.SplitHostPort(s.HTTP.Addr)
	n, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || portErr != nil || n == 0 {
		return s, errors.New("Invalid HTTP address")
	}
	u, err := url.Parse(s.DatabaseURL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" {
		return s, errors.New("Set DATABASE_URL to a PostgreSQL connection URL")
	}
	return s, nil
}
