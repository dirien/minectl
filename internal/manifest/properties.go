package manifest

import (
	"strconv"
	"strings"
)

// BedrockServerPort is the Bedrock server port. It matches the port that the
// minectl-sdk config template uses for Bedrock.
const BedrockServerPort = 19132

// BedrockUDPPorts is the default server-udp-ports value: <public_ip>:<port>:<port>.
var BedrockUDPPorts = "<public_ip>:" + strconv.Itoa(BedrockServerPort) + ":" + strconv.Itoa(BedrockServerPort)

// bedrockDefaultProperties are the server.properties defaults that Bedrock 1.26.x needs
// so players can join. NetherNet is the only transport that Bedrock supports: the server
// takes the signaling handshake on TCP server-port and then runs gameplay over UDP.
// server-udp-ports pins gameplay UDP to the server port instead of random ephemeral
// ports, so one TCP+UDP firewall rule on that port is enough. The <public_ip> prefix
// makes the server advertise its public IP for gameplay UDP, so clients can join on
// clouds that NAT the public IP. minectl-sdk resolves the placeholder on the server
// before every start.
var bedrockDefaultProperties = []struct{ key, value string }{
	{"transport", "nethernet"},
	{"server-udp-ports", BedrockUDPPorts},
}

// WithEditionDefaultProperties adds server.properties defaults that an edition
// needs to accept connections. It keeps any value the user already set.
// Only the bedrock edition has defaults; other editions are returned unchanged.
func WithEditionDefaultProperties(edition, properties string) string {
	if edition != "bedrock" {
		return properties
	}
	set := map[string]bool{}
	for line := range strings.SplitSeq(properties, "\n") {
		key, _, _ := strings.Cut(strings.TrimSpace(line), "=")
		set[strings.TrimSpace(key)] = true
	}
	lines := []string{}
	if trimmed := strings.TrimRight(properties, "\n"); trimmed != "" {
		lines = append(lines, trimmed)
	}
	for _, p := range bedrockDefaultProperties {
		if !set[p.key] {
			lines = append(lines, p.key+"="+p.value)
		}
	}
	return strings.Join(lines, "\n")
}
