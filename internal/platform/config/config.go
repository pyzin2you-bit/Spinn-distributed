// packegae config reads a service's config
package config

import (
	"log/slog"
	"time"
)

// config is everything a Spinn service reads from its environment
type Config struct{
	Service			string
	Env				string
	HTTPAddr		string
	DatabaseURL		string
	LogLEvel		slog.Level
	ShutdownTimeout	time.Duration
}


//load reads one service's config throght getenv. On a laptop everything has a default
//and in prod, database url nmust be set

func Load(service string, addr string, getenv func(string) string) (Config, error){
	c:=Config{
		Service:		service,
		Env:			or(getenv("SPINN_ENV"),"dev"),
		HTTPAddr:		or(getenv("HTTP_ADDR"), addr),
		DatabaseURL:	getenv("DATABASE_URL"),
	}
}