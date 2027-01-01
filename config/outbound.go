package config

// TransportIgnoresOutbound reports whether the transport uses a packet
// carrier rather than the TCP dialer to which the outbound options apply.
func TransportIgnoresOutbound(t TransportType) bool {
	switch t {
	case UDP, KCP, XDI, PCK, QUIC, SPOOF:
		return true
	}
	return false
}
