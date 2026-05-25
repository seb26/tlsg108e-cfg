package cfg

import "bytes"

// Hostname starts at 0x17 (format spec said 0x18 but that was off-by-one;
// observed via smoke test against a known config with hostname "sw1").
const hostnameOffset = 0x17

type hostnameSection struct{}

func (hostnameSection) Name() string { return "hostname" }

func (hostnameSection) Decode(raw []byte, cfg *Config) error {
	tail := raw[hostnameOffset:]
	end := bytes.IndexByte(tail, 0)
	if end < 0 {
		end = len(tail)
	}
	cfg.Hostname = string(tail[:end])
	return nil
}
