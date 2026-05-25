package cfg

import (
	"reflect"
	"testing"
)

func TestPortsFromMask(t *testing.T) {
	tests := []struct {
		name string
		mask uint8
		want []int
	}{
		{"empty", 0x00, nil},
		{"port1 only", 0x01, []int{1}},
		{"port8 only", 0x80, []int{8}},
		{"all ports", 0xff, []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{"sparse 1,4,5", 0x19, []int{1, 4, 5}},
		{"sparse 6,7,8", 0xe0, []int{6, 7, 8}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PortsFromMask(tt.mask)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("PortsFromMask(%#x) = %v, want %v", tt.mask, got, tt.want)
			}
		})
	}
}
