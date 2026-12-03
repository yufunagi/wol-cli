package wol

import (
	"bytes"
	"net"
	"testing"
	"time"
)

func TestParseMAC(t *testing.T) {
	want := [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}

	validCases := []string{
		"AA:BB:CC:DD:EE:FF",
		"aa:bb:cc:dd:ee:ff",
		"AA-BB-CC-DD-EE-FF",
		"aa-bb-cc-dd-ee-ff",
		"AABBCCDDEEFF",
		"aabbccddeeff",
		"  aa:bb:cc:dd:ee:ff  ",
	}
	for _, tc := range validCases {
		got, err := ParseMAC(tc)
		if err != nil {
			t.Errorf("ParseMAC(%q) unexpected error: %v", tc, err)
			continue
		}
		if got != want {
			t.Errorf("ParseMAC(%q) = %x, want %x", tc, got, want)
		}
		if f := FormatMAC(got); f != "AA:BB:CC:DD:EE:FF" {
			t.Errorf("FormatMAC(%x) = %q, want AA:BB:CC:DD:EE:FF", got, f)
		}
	}

	invalidCases := []string{
		"",
		"AA:BB:CC:DD:EE",
		"AA:BB:CC:DD:EE:FF:00",
		"AA:BB:CC:DD:EE:GG",
		"A:BB:CC:DD:EE:FF",
		"AA:BB-CC:DD:EE:FF",
		"AABBCCDDEE",
		"not-a-mac",
	}
	for _, tc := range invalidCases {
		if _, err := ParseMAC(tc); err == nil {
			t.Errorf("ParseMAC(%q) expected error, got nil", tc)
		}
	}
}

func TestBuildMagicPacket(t *testing.T) {
	mac := [6]byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xAB}
	pkt := BuildMagicPacket(mac)

	if len(pkt) != MagicPacketSize {
		t.Fatalf("len(pkt) = %d, want %d", len(pkt), MagicPacketSize)
	}
	for i := 0; i < 6; i++ {
		if pkt[i] != 0xFF {
			t.Fatalf("header byte %d = 0x%02X, want 0xFF", i, pkt[i])
		}
	}
	for i := 0; i < 16; i++ {
		chunk := pkt[6+i*6 : 6+(i+1)*6]
		if !bytes.Equal(chunk, mac[:]) {
			t.Fatalf("repeat %d = %x, want %x", i, chunk, mac)
		}
	}
}

func TestValidatePortAndBroadcast(t *testing.T) {
	if err := ValidatePort(9); err != nil {
		t.Errorf("ValidatePort(9) unexpected error: %v", err)
	}
	if err := ValidatePort(0); err == nil {
		t.Errorf("ValidatePort(0) expected error")
	}
	if err := ValidatePort(65536); err == nil {
		t.Errorf("ValidatePort(65536) expected error")
	}

	if _, err := ValidateBroadcast("255.255.255.255"); err != nil {
		t.Errorf("ValidateBroadcast(255.255.255.255) unexpected error: %v", err)
	}
	if _, err := ValidateBroadcast("192.168.1.255"); err != nil {
		t.Errorf("ValidateBroadcast(192.168.1.255) unexpected error: %v", err)
	}
	if _, err := ValidateBroadcast("not-an-ip"); err == nil {
		t.Errorf("ValidateBroadcast(not-an-ip) expected error")
	}
	if _, err := ValidateBroadcast("::1"); err == nil {
		t.Errorf("ValidateBroadcast(::1) expected error for IPv6")
	}
}

func TestSendLoopback(t *testing.T) {
	ln, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatalf("ListenUDP: %v", err)
	}
	defer ln.Close()

	port := ln.LocalAddr().(*net.UDPAddr).Port
	mac := [6]byte{0xDE, 0xAD, 0xBE, 0xEF, 0x00, 0x01}

	if err := Send(mac, "127.0.0.1", port, ""); err != nil {
		t.Fatalf("Send: %v", err)
	}

	_ = ln.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 256)
	n, _, err := ln.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("ReadFromUDP: %v", err)
	}

	want := BuildMagicPacket(mac)
	if !bytes.Equal(buf[:n], want) {
		t.Fatalf("received packet mismatch: got %d bytes, want %d bytes", n, len(want))
	}
}

func TestResolveInterfaceIPv4(t *testing.T) {
	if _, err := ResolveInterfaceIPv4(""); err == nil {
		t.Errorf("ResolveInterfaceIPv4(\"\") expected error")
	}
	if _, err := ResolveInterfaceIPv4("non-existent-interface-xyz-999"); err == nil {
		t.Errorf("ResolveInterfaceIPv4(non-existent) expected error")
	}

	// Find any local interface that has an IPv4 address and verify resolution succeeds.
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatalf("net.Interfaces: %v", err)
	}
	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		hasIPv4 := false
		for _, a := range addrs {
			if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.To4() != nil {
				hasIPv4 = true
				break
			}
		}
		if hasIPv4 {
			ip, err := ResolveInterfaceIPv4(iface.Name)
			if err != nil {
				t.Fatalf("ResolveInterfaceIPv4(%q) unexpected error: %v", iface.Name, err)
			}
			if ip.To4() == nil {
				t.Fatalf("ResolveInterfaceIPv4(%q) returned non-IPv4: %v", iface.Name, ip)
			}
			return
		}
	}
	t.Skip("no interface with IPv4 address available in this environment")
}
