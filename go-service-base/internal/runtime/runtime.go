package runtime

import (
	"github.com/passadocar/go-service-base/cfg"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type Runtime struct {
	Logger zerolog.Logger
	Envs   *cfg.Environment
}

func New() *Runtime {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	logger := log.With().Str("service", cfg.Env().ServiceName).Logger()

	return &Runtime{
		Logger: logger,
		Envs:   cfg.Env(),
	}
}
