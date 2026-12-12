package postgres

import (
	"net"
	"net/url"
	"time"
)

type Config struct {
	Host      string        `env:"HOST,required"`
	Port      string        `env:"PORT" envDefault:"5432"`
	User      string        `env:"USER,required"`
	Password  string        `env:"PASSWORD,required"`
	DB        string        `env:"DB,required"`
	SSLMode   string        `env:"SSL_MODE" envDefault:"disable"`
	Timeout   time.Duration `env:"TIMEOUT" envDefault:"5s"`
	OpTimeout time.Duration `env:"OP_TIMEOUT" envDefault:"3s"`
}

func (c Config) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, c.Port),
		Path:     c.DB,
		RawQuery: url.Values{"sslmode": []string{c.SSLMode}}.Encode(),
	}
	return u.String()
}
