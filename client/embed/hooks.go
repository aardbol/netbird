package embed

// IFaceDiscover supplies network interface descriptions for ICE candidates on
// platforms where Go's interface enumeration is restricted (e.g. Android).
type IFaceDiscover interface {
	IFaces() (string, error)
}

// NetworkChangeListener receives OS network change notifications from the host
// application.
type NetworkChangeListener interface {
	OnNetworkChanged(network string)
	SetInterfaceIP(ipv4 string, ipv6 string)
}
