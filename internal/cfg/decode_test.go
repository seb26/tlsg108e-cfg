package cfg

import (
	"encoding/binary"
	"reflect"
	"testing"
)

// vlanEntry describes a synthetic VLAN row written into a test buffer.
type vlanEntry struct {
	vid         uint16
	name        string
	memberMask  uint8
	taggedMask  uint8
}

// buildBuf builds a synthetic 2258-byte config buffer.
func buildBuf(hostname string, pvids [NumPorts]uint16, vlans []vlanEntry) []byte {
	buf := make([]byte, ExpectedSize)

	copy(buf[hostnameOffset:], hostname)

	for i, v := range pvids {
		binary.BigEndian.PutUint16(buf[pvidOffset+i*2:], v)
	}

	for i, e := range vlans {
		if i >= vlanMaxEntries {
			break
		}
		off := vlanTableOffset + i*vlanEntrySize
		binary.BigEndian.PutUint16(buf[off+vlanFieldVID:], e.vid)
		copy(buf[off+vlanFieldName:off+vlanFieldName+vlanFieldNameLen], e.name)
		buf[off+vlanFieldMemberMask] = e.memberMask
		buf[off+vlanFieldTaggedMask] = e.taggedMask
		buf[off+vlanFieldFlag] = vlanFlagValid
	}

	return buf
}

func TestDecode_WrongSize(t *testing.T) {
	_, err := Decode(make([]byte, 100))
	if err == nil {
		t.Fatal("expected error on short input")
	}
}

func TestDecode_HostnameAndPVIDs(t *testing.T) {
	buf := buildBuf("sw1", [NumPorts]uint16{20, 1, 1, 20, 20, 170, 170, 170}, nil)
	c, err := Decode(buf)
	if err != nil {
		t.Fatal(err)
	}
	if c.Hostname != "sw1" {
		t.Errorf("hostname: got %q, want sw1", c.Hostname)
	}
	want := [NumPorts]uint16{20, 1, 1, 20, 20, 170, 170, 170}
	for i, w := range want {
		if c.Ports[i].PVID != w {
			t.Errorf("port%d pvid: got %d, want %d", i+1, c.Ports[i].PVID, w)
		}
	}
}

func TestDecode_VLANTranspose(t *testing.T) {
	// VLAN 1 "Default": members 1..8, all untagged
	// VLAN 10 "mgmt":    members 1,4,5; tagged on 1
	// VLAN 20 "services": members 1..8; tagged on 1,4
	buf := buildBuf("sw1",
		[NumPorts]uint16{20, 1, 1, 20, 20, 1, 1, 1},
		[]vlanEntry{
			{vid: 1, name: "Default", memberMask: 0xff, taggedMask: 0x00},
			{vid: 10, name: "mgmt", memberMask: 0x19, taggedMask: 0x01},
			{vid: 20, name: "services", memberMask: 0xff, taggedMask: 0x09},
		},
	)
	c, err := Decode(buf)
	if err != nil {
		t.Fatal(err)
	}

	if c.VLANs[1] != "Default" || c.VLANs[10] != "mgmt" || c.VLANs[20] != "services" {
		t.Errorf("vlan name registry wrong: %v", c.VLANs)
	}

	// port1: tagged=[10, 20], untagged=[1]
	if !reflect.DeepEqual(c.Ports[0].Tagged, []uint16{10, 20}) {
		t.Errorf("port1 tagged: got %v, want [10 20]", c.Ports[0].Tagged)
	}
	if !reflect.DeepEqual(c.Ports[0].Untagged, []uint16{1}) {
		t.Errorf("port1 untagged: got %v, want [1]", c.Ports[0].Untagged)
	}

	// port2: tagged=[], untagged=[1, 20]
	if len(c.Ports[1].Tagged) != 0 {
		t.Errorf("port2 tagged: got %v, want []", c.Ports[1].Tagged)
	}
	if !reflect.DeepEqual(c.Ports[1].Untagged, []uint16{1, 20}) {
		t.Errorf("port2 untagged: got %v, want [1 20]", c.Ports[1].Untagged)
	}

	// port4: tagged=[20], untagged=[1, 10]
	if !reflect.DeepEqual(c.Ports[3].Tagged, []uint16{20}) {
		t.Errorf("port4 tagged: got %v, want [20]", c.Ports[3].Tagged)
	}
	if !reflect.DeepEqual(c.Ports[3].Untagged, []uint16{1, 10}) {
		t.Errorf("port4 untagged: got %v, want [1 10]", c.Ports[3].Untagged)
	}

	// port8: tagged=[], untagged=[1, 20]
	if len(c.Ports[7].Tagged) != 0 {
		t.Errorf("port8 tagged: got %v, want []", c.Ports[7].Tagged)
	}
	if !reflect.DeepEqual(c.Ports[7].Untagged, []uint16{1, 20}) {
		t.Errorf("port8 untagged: got %v, want [1 20]", c.Ports[7].Untagged)
	}
}

func TestDecode_StopsAtInvalidFlag(t *testing.T) {
	// Slot 0: valid entry VID=1.
	// Slot 1: flag stays 0x00 → decoder must break here.
	// Slot 2: manually written valid-looking VID=99 entry. Decoder must NOT read it.
	buf := buildBuf("sw", [NumPorts]uint16{}, []vlanEntry{
		{vid: 1, name: "Default", memberMask: 0xff, taggedMask: 0x00},
	})
	slot2 := vlanTableOffset + 2*vlanEntrySize
	binary.BigEndian.PutUint16(buf[slot2+vlanFieldVID:], 99)
	copy(buf[slot2+vlanFieldName:slot2+vlanFieldName+vlanFieldNameLen], "should-not-appear")
	buf[slot2+vlanFieldFlag] = vlanFlagValid

	c, err := Decode(buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.VLANs) != 1 {
		t.Errorf("got %d VLANs, want 1 (decoder did not stop at invalid flag)", len(c.VLANs))
	}
	if _, ok := c.VLANs[99]; ok {
		t.Errorf("VLAN 99 was read past invalid flag — break is broken")
	}
}

func TestDecode_SkipsZeroVID(t *testing.T) {
	buf := buildBuf("sw", [NumPorts]uint16{},
		[]vlanEntry{
			{vid: 0, name: "ignored", memberMask: 0xff, taggedMask: 0},
			{vid: 5, name: "real", memberMask: 0x01, taggedMask: 0},
		},
	)
	c, err := Decode(buf)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.VLANs[0]; ok {
		t.Error("VID 0 should be skipped")
	}
	if c.VLANs[5] != "real" {
		t.Errorf("VID 5 missing: %v", c.VLANs)
	}
}
