package test

import (
	"github.com/philosowaffle/traggo/logger"
	"github.com/rs/zerolog"
)

func init() {
	logger.Init(zerolog.WarnLevel)
}
