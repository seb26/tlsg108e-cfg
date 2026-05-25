package cfg

const ExpectedSize = 2258
const NumPorts = 8

type Config struct {
	Hostname string
	VLANs    map[uint16]string
	PVIDs    [NumPorts]uint16
	Ports    [NumPorts]PortVLANs
}

type PortVLANs struct {
	Tagged   []uint16
	Untagged []uint16
}

type Section interface {
	Name() string
	Decode(raw []byte, cfg *Config) error
}
