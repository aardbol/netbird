package embed

// DNSInfo describes the client's in-tunnel DNS resolver.
type DNSInfo struct {
	// IP is the DNS server address inside the NetBird overlay network.
	IP string
	// Port is the DNS server port (currently always 53).
	Port int
	// SearchDomains are the DNS search domains configured for the peer.
	SearchDomains []string
}

// DNSInfo returns the client's in-tunnel DNS server address and search domains.
func (c *Client) DNSInfo() (DNSInfo, error) {
	engine, err := c.getEngine()
	if err != nil {
		return DNSInfo{}, err
	}
	ip, domains, err := engine.DNSInfo()
	if err != nil {
		return DNSInfo{}, err
	}
	return DNSInfo{
		IP:            ip.String(),
		Port:          53,
		SearchDomains: domains,
	}, nil
}
