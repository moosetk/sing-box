package option

type ZeroTierEndpointOptions struct {
	DialerOptions
	NetworkID           string                `json:"network_id"`
	IdentitySecret      string                `json:"identity_secret,omitempty"`
	StateDirectory      string                `json:"state_directory,omitempty"`
	Moons               []ZeroTierMoonOptions `json:"moons,omitempty"`
	Planet              string                `json:"planet,omitempty"`
	SystemInterface     bool                  `json:"system_interface,omitempty"`
	SystemInterfaceName string                `json:"system_interface_name,omitempty"`
	SystemInterfaceMTU  uint32                `json:"system_interface_mtu,omitempty"`
	AcceptRoutes        bool                  `json:"accept_routes,omitempty"`
	MTU                 uint32                `json:"mtu,omitempty"`
	PhysicalMTU         uint32                `json:"physical_mtu,omitempty"`
	ListenPort          uint16                `json:"listen_port,omitempty"`
	SecondaryPort       uint16                `json:"secondary_port,omitempty"`
	TCPFallbackMode     string                `json:"tcp_fallback_mode,omitempty"`
	TCPFallbackRelay    string                `json:"tcp_fallback_relay,omitempty"`
	UDPTimeout          UDPTimeoutCompat      `json:"udp_timeout,omitempty"`
	LowBandwidth        bool                  `json:"low_bandwidth,omitempty"`
	EncryptedHello      bool                  `json:"encrypted_hello,omitempty"`
}

type ZeroTierMoonOptions struct {
	World string `json:"world"`
	Seed  string `json:"seed"`
}
