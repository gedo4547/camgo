package cluster

type ClusterProvider interface {
	Start(bindEndpoint string, master ClusterMasterer) error
	Stop()
}
