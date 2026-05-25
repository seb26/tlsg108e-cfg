package cfg

import (
	"bytes"
	"encoding/binary"
	"sort"
)

const (
	vlanTableOffset = 0x4a4
	vlanEntrySize   = 26
	vlanMaxEntries  = 8

	vlanFieldVID         = 0
	vlanFieldName        = 2
	vlanFieldNameLen     = 16
	vlanFieldMemberMask  = 20
	vlanFieldTaggedMask  = 24
	vlanFieldFlag        = 25
	vlanFlagValid   byte = 0x01
)

type vlanSection struct{}

func (vlanSection) Name() string { return "vlan" }

func (vlanSection) Decode(raw []byte, cfg *Config) error {
	cfg.VLANs = make(map[uint16]string)

	for i := 0; i < vlanMaxEntries; i++ {
		entry := raw[vlanTableOffset+i*vlanEntrySize : vlanTableOffset+(i+1)*vlanEntrySize]

		if entry[vlanFieldFlag] != vlanFlagValid {
			break
		}

		vid := binary.BigEndian.Uint16(entry[vlanFieldVID:])
		if vid == 0 {
			continue
		}

		nameBytes := entry[vlanFieldName : vlanFieldName+vlanFieldNameLen]
		if end := bytes.IndexByte(nameBytes, 0); end >= 0 {
			nameBytes = nameBytes[:end]
		}
		cfg.VLANs[vid] = string(nameBytes)

		memberMask := entry[vlanFieldMemberMask]
		taggedMask := entry[vlanFieldTaggedMask]
		untaggedMask := memberMask &^ taggedMask

		for _, port := range PortsFromMask(taggedMask) {
			cfg.Ports[port-1].Tagged = append(cfg.Ports[port-1].Tagged, vid)
		}
		for _, port := range PortsFromMask(untaggedMask) {
			cfg.Ports[port-1].Untagged = append(cfg.Ports[port-1].Untagged, vid)
		}
	}

	for i := range cfg.Ports {
		sort.Slice(cfg.Ports[i].Tagged, func(a, b int) bool { return cfg.Ports[i].Tagged[a] < cfg.Ports[i].Tagged[b] })
		sort.Slice(cfg.Ports[i].Untagged, func(a, b int) bool { return cfg.Ports[i].Untagged[a] < cfg.Ports[i].Untagged[b] })
	}

	return nil
}
