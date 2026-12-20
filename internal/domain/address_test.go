package domain

import (
	"errors"
	"net"
	"strings"
	"testing"
)

func TestCanonicalAddress(t *testing.T) {
	t.Parallel()

	valid := []struct {
		name    string
		address string
		want    string
	}{
		{name: "ipv4", address: "192.168.1.10:8080", want: "192.168.1.10:8080"},
		{name: "trims surrounding spaces", address: "  host.example:8080  ", want: "host.example:8080"},
		{name: "lowercases and strips trailing dot", address: "Example.COM.:443", want: "example.com:443"},
		{name: "localhost", address: "localhost:1", want: "localhost:1"},
		{name: "normalizes port width", address: "host.example:0080", want: "host.example:80"},
		{name: "ipv6", address: "[::1]:9000", want: "[::1]:9000"},
		{name: "unmaps ipv4-mapped ipv6", address: "[::ffff:192.0.2.1]:80", want: "192.0.2.1:80"},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := CanonicalAddress(tt.address)
			if err != nil {
				t.Fatalf("CanonicalAddress(%q): %v", tt.address, err)
			}
			if got != tt.want {
				t.Errorf("CanonicalAddress(%q) = %q, want %q", tt.address, got, tt.want)
			}
		})
	}

	invalid := []struct {
		name    string
		address string
	}{
		{name: "empty", address: ""},
		{name: "missing port", address: "192.168.1.10"},
		{name: "empty host", address: ":8080"},
		{name: "zero port", address: "192.168.1.10:0"},
		{name: "port too large", address: "192.168.1.10:65536"},
		{name: "negative port", address: "192.168.1.10:-1"},
		{name: "non-numeric port", address: "192.168.1.10:abc"},
		{name: "space in host", address: "bad host:8080"},
		{name: "leading hyphen", address: "-bad.example:8080"},
		{name: "trailing hyphen", address: "bad-.example:8080"},
		{name: "invalid character", address: "exa_mple.com:8080"},
		{name: "empty label", address: "a..b:8080"},
		{name: "label too long", address: strings.Repeat("a", 64) + ".com:8080"},
		{name: "host too long", address: strings.Repeat("a.", 126) + "com:8080"},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := CanonicalAddress(tt.address)
			if !errors.Is(err, ErrInvalidAddress) {
				t.Fatalf("CanonicalAddress(%q) error = %v, want %v", tt.address, err, ErrInvalidAddress)
			}
			if got != "" {
				t.Errorf("CanonicalAddress(%q) = %q, want empty string", tt.address, got)
			}
		})
	}
}

func TestParseIPv4(t *testing.T) {
	t.Parallel()

	valid := []string{"192.168.1.5", "127.0.0.1", "10.0.0.1"}
	for _, input := range valid {
		t.Run("valid "+input, func(t *testing.T) {
			t.Parallel()
			ip, err := ParseIPv4(input)
			if err != nil {
				t.Fatalf("ParseIPv4(%q): %v", input, err)
			}
			if ip.String() != input {
				t.Errorf("ParseIPv4(%q) = %q, want %q", input, ip.String(), input)
			}
		})
	}

	invalid := []string{"not-an-ip", "::1", "", "2001:db8::1"}
	for _, input := range invalid {
		t.Run("invalid "+input, func(t *testing.T) {
			t.Parallel()
			ip, err := ParseIPv4(input)
			if !errors.Is(err, ErrInvalidAddress) {
				t.Fatalf("ParseIPv4(%q) error = %v, want %v", input, err, ErrInvalidAddress)
			}
			if ip != nil {
				t.Errorf("ParseIPv4(%q) = %v, want nil", input, ip)
			}
		})
	}
}

func TestInterfaceAddress(t *testing.T) {
	t.Parallel()

	t.Run("formats network", func(t *testing.T) {
		t.Parallel()
		addr := InterfaceAddress{
			Name:    "eth0",
			Network: &net.IPNet{IP: net.ParseIP("10.0.0.1"), Mask: net.CIDRMask(24, 32)},
		}
		if got := addr.IP(); got != "10.0.0.1" {
			t.Errorf("IP() = %q, want %q", got, "10.0.0.1")
		}
		if got := addr.NetworkString(); got != "10.0.0.1/24" {
			t.Errorf("NetworkString() = %q, want %q", got, "10.0.0.1/24")
		}
	})

	t.Run("nil network is safe", func(t *testing.T) {
		t.Parallel()
		addr := InterfaceAddress{Name: "nilnet"}
		if got := addr.IP(); got != "" {
			t.Errorf("IP() = %q, want empty string", got)
		}
		if got := addr.NetworkString(); got != "" {
			t.Errorf("NetworkString() = %q, want empty string", got)
		}
	})
}
