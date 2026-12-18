package runtime

import (
	"errors"
	"io"
	"os"

	"github.com/gedo4547/camgo/addresses"
	"github.com/gedo4547/camgo/cluster"
	"github.com/gedo4547/camgo/metrics"

	"github.com/rs/zerolog"
)

type RuntimeOptions struct {
	Address        addresses.Address
	LoggerOptions  *LoggerOptions
	RemoteOptions  *RemoteOptions
	MetricsOptions *MetricsCollectorOptions
}

func NewMetricsCollectorOptions() *MetricsCollectorOptions {
	return &MetricsCollectorOptions{}
}

type MetricsCollectorOptions struct {
	pefreshPeriodms uint16
	collector       metrics.EnvironmentCollector
	huburl          string
}

func (eo *MetricsCollectorOptions) SetMetricsHuburl(url string) *MetricsCollectorOptions {
	eo.huburl = url
	return eo
}

func (eo *MetricsCollectorOptions) SetRefreshPeriod(ms uint16) *MetricsCollectorOptions {
	eo.pefreshPeriodms = ms
	return eo
}

func (eo *MetricsCollectorOptions) SetEnvironmentCollector(collector metrics.EnvironmentCollector) *MetricsCollectorOptions {
	eo.collector = collector
	return eo
}

func NewRemoteOptions() *RemoteOptions {
	return &RemoteOptions{}
}

type RemoteOptions struct {
	bind            uint16
	clusterProvider cluster.ClusterProvider
}

func (ro *RemoteOptions) SetBindEndpoint(port uint16) *RemoteOptions {
	ro.bind = port

	return ro
}

func (ro *RemoteOptions) SetClusterDiscover(provider cluster.ClusterProvider) *RemoteOptions {
	if provider == nil {
		panic(errors.New("provider is null"))
	}
	ro.clusterProvider = provider
	return ro
}

func NewLoggerOptions() *LoggerOptions {
	return &LoggerOptions{}
}

type LoggerOptions struct {
	writer io.Writer
	level  zerolog.Level
}

func (l *LoggerOptions) MinlevelWithDBG() *LoggerOptions {
	l.level = zerolog.DebugLevel
	return l
}

func (l *LoggerOptions) MinlevelWithINF() *LoggerOptions {
	l.level = zerolog.InfoLevel
	return l
}

func (l *LoggerOptions) MinlevelWithWRN() *LoggerOptions {
	l.level = zerolog.WarnLevel
	return l
}

func (l *LoggerOptions) MinlevelWithERR() *LoggerOptions {
	l.level = zerolog.ErrorLevel
	return l
}

func (l *LoggerOptions) MinlevelWithFTL() *LoggerOptions {
	l.level = zerolog.FatalLevel
	return l
}

func (l *LoggerOptions) SetWriter(writer io.Writer) *LoggerOptions {
	if writer == nil {
		writer = os.Stdout
	}
	l.writer = writer
	return l
}
