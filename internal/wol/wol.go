package wol

import (
	"encoding/hex"
	"fmt"
	"net"
	"strings"
)

const (
	DefaultPort      = 9
	DefaultBroadcast = "255.255.255.255"
	MagicPacketSize  = 102
)

// ParseMAC parses a MAC address in AA:BB:CC:DD:EE:FF, AA-BB-CC-DD-EE-FF, or AABBCCDDEEFF format.
func ParseMAC(raw string) ([6]byte, error) {
	var mac [6]byte
	s := strings.TrimSpace(raw)
	if s == "" {
		return mac, fmt.Errorf("MAC address is empty")
	}

	var hexStr string
	switch {
	case strings.Contains(s, ":"):
		parts := strings.Split(s, ":")
		if len(parts) != 6 {
			return mac, fmt.Errorf("invalid MAC address %q: expected 6 colon-separated octets", raw)
		}
		for _, p := range parts {
			if len(p) != 2 {
				return mac, fmt.Errorf("invalid MAC address %q: each octet must be 2 hex digits", raw)
			}
		}
		hexStr = strings.Join(parts, "")
	case strings.Contains(s, "-"):
		parts := strings.Split(s, "-")
		if len(parts) != 6 {
			return mac, fmt.Errorf("invalid MAC address %q: expected 6 hyphen-separated octets", raw)
		}
		for _, p := range parts {
			if len(p) != 2 {
				return mac, fmt.Errorf("invalid MAC address %q: each octet must be 2 hex digits", raw)
			}
		}
		hexStr = strings.Join(parts, "")
	default:
		if len(s) != 12 {
			return mac, fmt.Errorf("invalid MAC address %q: expected 12 hex digits or 6 separated octets", raw)
		}
		hexStr = s
	}

	b, err := hex.DecodeString(hexStr)
	if err != nil || len(b) != 6 {
		return mac, fmt.Errorf("invalid MAC address %q: contains non-hex characters", raw)
	}
	copy(mac[:], b)
	return mac, nil
}

// FormatMAC returns a normalized uppercase colon-separated MAC address string.
func FormatMAC(mac [6]byte) string {
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X",
		mac[0], mac[1], mac[2], mac[3], mac[4], mac[5])
}

// ValidatePort checks that port is within the valid UDP port range 1..65535.
func ValidatePort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid port %d: must be between 1 and 65535", port)
	}
	return nil
}

// ValidateBroadcast checks that addr is a valid IPv4 address.
func ValidateBroadcast(addr string) (net.IP, error) {
	ip := net.ParseIP(strings.TrimSpace(addr))
	if ip == nil {
		return nil, fmt.Errorf("invalid broadcast IP %q", addr)
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return nil, fmt.Errorf("invalid broadcast IP %q: must be an IPv4 address", addr)
	}
	return ip4, nil
}

// BuildMagicPacket constructs a 102-byte Wake-on-LAN magic packet.
func BuildMagicPacket(mac [6]byte) []byte {
	pkt := make([]byte, MagicPacketSize)
	for i := 0; i < 6; i++ {
		pkt[i] = 0xFF
	}
	for i := 0; i < 16; i++ {
		copy(pkt[6+i*6:6+(i+1)*6], mac[:])
	}
	return pkt
}

// Send transmits a Wake-on-LAN magic packet over UDPv4 to broadcastIP:port.
func Send(mac [6]byte, broadcastIP string, port int) error {
	ip4, err := ValidateBroadcast(broadcastIP)
	if err != nil {
		return err
	}
	if err := ValidatePort(port); err != nil {
		return err
	}

	pkt := BuildMagicPacket(mac)

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return fmt.Errorf("open UDP socket: %w", err)
	}
	defer conn.Close()

	dst := &net.UDPAddr{IP: ip4, Port: port}
	n, err := conn.WriteToUDP(pkt, dst)
	if err != nil {
		return fmt.Errorf("send magic packet to %s: %w", dst.String(), err)
	}
	if n != len(pkt) {
		return fmt.Errorf("short write: sent %d of %d bytes", n, len(pkt))
	}
	return nil
}
