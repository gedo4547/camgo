package addresses

func NewAddress(clusterId string, serviceId string) Address {
	return Address{
		clusterId: clusterId,
		serviceId: serviceId,
	}
}

var (
	EmptyAddress = Address{clusterId: "", serviceId: ""}
	LocalAddress = Address{clusterId: "local", serviceId: "any"}
)

type Address struct {
	clusterId string
	serviceId string
}

func (a Address) GetClusterId() string {
	return a.clusterId
}

func (a Address) GetServiceId() string {
	return a.serviceId
}

func (a Address) String() string {
	return a.clusterId + ":" + a.serviceId
}

// func (a Address) Equal(other Address) bool {
// 	return a.clusterId == other.clusterId && a.serviceId == other.serviceId
// }
