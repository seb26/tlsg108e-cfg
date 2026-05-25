package cfg

const ExpectedSize = 2258
const NumPorts = 8

type Config struct {
	Hostname string
	VLANs    map[uint16]string
	Ports    [NumPorts]Port
}

type Port struct {
	PVID     uint16
	Tagged   []uint16
	Untagged []uint16
}

type Section interface {
	Name() string
	Decode(raw []byte, cfg *Config) error
}
