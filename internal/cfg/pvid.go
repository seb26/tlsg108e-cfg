package cfg

import "encoding/binary"

const pvidOffset = 0x400

type pvidSection struct{}

func (pvidSection) Name() string { return "pvid" }

func (pvidSection) Decode(raw []byte, cfg *Config) error {
	for i := 0; i < NumPorts; i++ {
		cfg.Ports[i].PVID = binary.BigEndian.Uint16(raw[pvidOffset+i*2:])
	}
	return nil
}
