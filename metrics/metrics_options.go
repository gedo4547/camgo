package metrics

import (
	"github.com/gedo4547/camgo/actors"

	"github.com/rs/zerolog"
)

type MetricsOptions struct {
	Huburl          string
	BindEndpoint    string
	PefreshPeriodms uint16
	System          *actors.ActorSystem
	EnvCollector    EnvironmentCollector
	Logger          *zerolog.Logger
}
