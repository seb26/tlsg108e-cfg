package yamlout

import (
	"fmt"
	"sort"
	"strings"

	"tlsg108e-cfg/internal/cfg"
)

// Emit renders cfg as deterministic YAML.
func Emit(c *cfg.Config) string {
	var b strings.Builder

	fmt.Fprintf(&b, "hostname: %s\n", quoteIfNeeded(c.Hostname))
	b.WriteString("\n")

	b.WriteString("vlans:\n")
	vids := make([]uint16, 0, len(c.VLANs))
	for vid := range c.VLANs {
		vids = append(vids, vid)
	}
	sort.Slice(vids, func(i, j int) bool { return vids[i] < vids[j] })
	for _, vid := range vids {
		fmt.Fprintf(&b, "  %d: %s\n", vid, quoteIfNeeded(c.VLANs[vid]))
	}
	b.WriteString("\n")

	b.WriteString("pvids:\n")
	for i := 0; i < cfg.NumPorts; i++ {
		fmt.Fprintf(&b, "  port%d: %d\n", i+1, c.PVIDs[i])
	}
	b.WriteString("\n")

	b.WriteString("vlan-ports:\n")
	for i := 0; i < cfg.NumPorts; i++ {
		fmt.Fprintf(&b, "  port%d:\n", i+1)
		fmt.Fprintf(&b, "    tagged: %s\n", flowList(c.Ports[i].Tagged))
		fmt.Fprintf(&b, "    untagged: %s\n", flowList(c.Ports[i].Untagged))
	}

	return b.String()
}

func flowList(vids []uint16) string {
	if len(vids) == 0 {
		return "[]"
	}
	parts := make([]string, len(vids))
	for i, v := range vids {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// quoteIfNeeded returns s wrapped in double quotes if YAML would otherwise
// misinterpret it. Conservative — quotes anything not a plain identifier.
func quoteIfNeeded(s string) string {
	if s == "" {
		return `""`
	}
	if needsQuoting(s) {
		return `"` + escape(s) + `"`
	}
	return s
}

func needsQuoting(s string) bool {
	switch strings.ToLower(s) {
	case "true", "false", "yes", "no", "on", "off", "null", "~":
		return true
	}
	first := s[0]
	if first >= '0' && first <= '9' {
		return true
	}
	if first == '-' || first == '?' || first == ':' || first == ',' ||
		first == '[' || first == ']' || first == '{' || first == '}' ||
		first == '#' || first == '&' || first == '*' || first == '!' ||
		first == '|' || first == '>' || first == '\'' || first == '"' ||
		first == '%' || first == '@' || first == '`' {
		return true
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == 0x7f {
			return true
		}
		if c == ':' || c == '#' || c == '"' || c == '\'' || c == '\\' {
			return true
		}
	}
	return false
}

func escape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		default:
			if c < 0x20 {
				fmt.Fprintf(&b, `\x%02x`, c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	return b.String()
}
