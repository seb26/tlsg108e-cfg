package cfg

// PortsFromMask returns the 1-indexed port numbers set in mask, ascending.
// Bit 0 = port 1, bit 7 = port 8.
func PortsFromMask(mask uint8) []int {
	var ports []int
	for i := 0; i < NumPorts; i++ {
		if mask&(1<<i) != 0 {
			ports = append(ports, i+1)
		}
	}
	return ports
}
