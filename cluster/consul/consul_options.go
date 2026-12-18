package consul

type ConsulOptions struct {
	consulEndpoint string
	refreshms      uint32
	ttlms          uint32
	dcsams         uint32
	clusters       []string
}

func NewConsulOptions(consulEndpoint string, refreshms uint32, ttlms, dcsams uint32, cluster ...string) ConsulOptions {
	return ConsulOptions{
		consulEndpoint: consulEndpoint,
		refreshms:      refreshms,
		ttlms:          ttlms,
		dcsams:         dcsams,
		clusters:       cluster,
	}
}
