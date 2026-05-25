package cfg

import "fmt"

var sections = []Section{
	hostnameSection{},
	pvidSection{},
	vlanSection{},
}

func Decode(raw []byte) (*Config, error) {
	if len(raw) != ExpectedSize {
		return nil, fmt.Errorf("unexpected config size: got %d bytes, want %d", len(raw), ExpectedSize)
	}

	cfg := &Config{}
	for _, s := range sections {
		if err := s.Decode(raw, cfg); err != nil {
			return nil, fmt.Errorf("decoding %s: %w", s.Name(), err)
		}
	}
	return cfg, nil
}
