package conf

import "fmt"

// ServerParams builds an in-memory validated server Conf for AnodE Panel
// without reading a YAML file from disk.
type ServerParams struct {
	Port        uint16
	Key         string
	KCPMode     string
	MTU         int
	Conn        int
	Interface   string
	LocalIP     string
	RouterMAC   string
	LocalFlags  []string
	RemoteFlags []string
}

// BuildServerConf populates defaults and validates a server Conf.
func BuildServerConf(p ServerParams) (*Conf, error) {
	c := &Conf{
		Role: "server",
		Log:  Log{Level_: "none"},
		Listen: Server{
			Addr_: fmt.Sprintf(":%d", p.Port),
		},
		Network: Network{
			Interface_: p.Interface,
			IPv4: Addr{
				Addr_:      fmt.Sprintf("%s:%d", p.LocalIP, p.Port),
				RouterMac_: p.RouterMAC,
			},
			TCP: TCP{
				LF_: p.LocalFlags,
				RF_: p.RemoteFlags,
			},
		},
		Transport: Transport{
			Protocol: "kcp",
			Conn:     p.Conn,
			Key_:     p.Key,
			KCP: &KCP{
				Mode: p.KCPMode,
				MTU:  p.MTU,
			},
		},
	}
	c.setDefaults()
	if err := c.validate(); err != nil {
		return nil, err
	}
	return c, nil
}
