package domain

// ConnectionMode is independent of the routing policy (proxy all / direct all).
type ConnectionMode string

const (
	ModeProxy       ConnectionMode = "proxy"
	ModeSystemProxy ConnectionMode = "system-proxy"
	ModeTUN         ConnectionMode = "tun"
)

func (m ConnectionMode) Label() string {
	switch m {
	case ModeSystemProxy:
		return "System Proxy"
	case ModeTUN:
		return "TUN"
	default:
		return "Proxy"
	}
}

// Keep the existing config.json proxy_type and state.json tun fields compatible.
func (c Connection) ConnectionMode(tun bool) ConnectionMode {
	if tun {
		return ModeTUN
	}
	if c.ProxyType == "system" {
		return ModeSystemProxy
	}
	return ModeProxy
}
