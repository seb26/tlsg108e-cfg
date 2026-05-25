package yamlout

import (
	"strings"
	"testing"

	"tlsg108e-cfg/internal/cfg"
)

func TestEmit_GoldenExample(t *testing.T) {
	c := &cfg.Config{
		Hostname: "sw1",
		VLANs: map[uint16]string{
			1:   "Default",
			10:  "mgmt",
			20:  "services",
			170: "externalh",
		},
		PVIDs: [cfg.NumPorts]uint16{20, 1, 1, 20, 20, 170, 170, 170},
		Ports: [cfg.NumPorts]cfg.PortVLANs{
			{Tagged: []uint16{10, 20}, Untagged: []uint16{1}},
			{Tagged: nil, Untagged: []uint16{1}},
			{Tagged: nil, Untagged: []uint16{1}},
			{Tagged: []uint16{20}, Untagged: []uint16{1}},
			{Tagged: []uint16{20}, Untagged: []uint16{1}},
			{Tagged: nil, Untagged: []uint16{170}},
			{Tagged: nil, Untagged: []uint16{170}},
			{Tagged: nil, Untagged: []uint16{170}},
		},
	}

	want := `hostname: sw1

vlans:
  1: Default
  10: mgmt
  20: services
  170: externalh

pvids:
  port1: 20
  port2: 1
  port3: 1
  port4: 20
  port5: 20
  port6: 170
  port7: 170
  port8: 170

vlan-ports:
  port1:
    tagged: [10, 20]
    untagged: [1]
  port2:
    tagged: []
    untagged: [1]
  port3:
    tagged: []
    untagged: [1]
  port4:
    tagged: [20]
    untagged: [1]
  port5:
    tagged: [20]
    untagged: [1]
  port6:
    tagged: []
    untagged: [170]
  port7:
    tagged: []
    untagged: [170]
  port8:
    tagged: []
    untagged: [170]
`

	got := Emit(c)
	if got != want {
		t.Errorf("Emit() mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestEmit_Deterministic(t *testing.T) {
	c := &cfg.Config{
		Hostname: "sw1",
		VLANs:    map[uint16]string{99: "z", 1: "a", 50: "m"},
	}
	first := Emit(c)
	for i := 0; i < 20; i++ {
		if Emit(c) != first {
			t.Fatal("Emit not deterministic across runs")
		}
	}
}

func TestQuoteIfNeeded(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"sw1", "sw1"},
		{"mgmt", "mgmt"},
		{"Default", "Default"},
		{"", `""`},
		{"true", `"true"`},
		{"NO", `"NO"`},
		{"1abc", `"1abc"`},
		{"has space", "has space"}, // spaces alone are allowed in plain scalars by our rules
		{"has:colon", `"has:colon"`},
		{"has#hash", `"has#hash"`},
		{`has"quote`, `"has\"quote"`},
	}
	for _, tt := range tests {
		if got := quoteIfNeeded(tt.in); got != tt.want {
			t.Errorf("quoteIfNeeded(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestEmit_QuotesReservedHostname(t *testing.T) {
	c := &cfg.Config{Hostname: "true", VLANs: map[uint16]string{}}
	got := Emit(c)
	if !strings.HasPrefix(got, `hostname: "true"`) {
		t.Errorf("expected quoted reserved hostname, got: %q", got[:20])
	}
}
