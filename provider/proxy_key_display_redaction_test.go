package main

import (
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/docopt/docopt-go"
	"github.com/urnetwork/connect"
	"golang.org/x/net/proxy"
)

// host:port is accepted only when both halves are safe to print, so a port
// that smuggles a parameter cannot ride through a valid-looking split.
func TestProxyKeyDisplayRejectsUnsafePortAndHost(t *testing.T) {
	unsafe := []string{
		"host:1080;password=secret",
		"host:1080 password=secret",
		"host:+1080",
		"host:0",
		"host:65536",
		"host:http",
		"ho;st:1080",
		"ho=st:1080",
		"host:1080%3Bpassword=secret",
		"socks5://alice:secret@host:1080/token",
	}

	for _, address := range unsafe {
		for _, key := range []string{address, (&connect.ProxySettings{Address: address, Auth: &proxy.Auth{User: "sppmr4vcnj"}}).Key()} {
			got := proxyKeyDisplay(key)
			for _, leak := range []string{"secret", "password", "1080;", "\x1f", "sppmr4vcnj"} {
				if strings.Contains(got, leak) {
					t.Errorf("display of %q leaks %q: %q", address, leak, got)
				}
			}
		}
	}

	for _, ok := range []string{"1.2.3.4:1080", "gw-1.example.com:65535", "[2001:db8::1]:1080", "direct"} {
		if got := redactedProxyAddress(ok); got != ok {
			t.Errorf("redactedProxyAddress(%q) = %q, want %q", ok, got, ok)
		}
	}
}

// Errors from provide formatting proxySettings.Address must not leak credentials
// if the address string is malformed and contains userinfo or parameters.
func TestProvideProxyAddressErrorsAreRedacted(t *testing.T) {
	malformed := "socks5://alice:secret@host:1080/token"
	settings := &connect.ProxySettings{
		Address: malformed,
	}

	errUnreachable := fmt.Errorf("proxy unreachable: %s", redactedProxyAddress(settings.Address))
	for _, leak := range []string{"alice", "secret", "token"} {
		if strings.Contains(errUnreachable.Error(), leak) {
			t.Errorf("errUnreachable leaks %q: %v", leak, errUnreachable)
		}
	}

	errBelowBar := fmt.Errorf("%w: %s (score %.2f)", errProxyURLBelowBar, redactedProxyAddress(settings.Address), 0.42)
	for _, leak := range []string{"alice", "secret", "token"} {
		if strings.Contains(errBelowBar.Error(), leak) {
			t.Errorf("errBelowBar leaks %q: %v", leak, errBelowBar)
		}
	}
}

func TestPercentEncodedProxyUserinfoIsRedacted(t *testing.T) {
	address := "socks5%3A%2F%2Falice%3Asecret%40host:1080"
	got := redactedProxyAddress(address)
	for _, secret := range []string{"alice", "secret"} {
		if strings.Contains(got, secret) {
			t.Errorf("redacted address leaks %q: %q", secret, got)
		}
	}
}

// Errors from h3 packet conn factory formatting proxySettings.Address must not leak credentials.
func TestH3PacketConnProxyAddressErrorsAreRedacted(t *testing.T) {
	malformed := "socks5://alice:secret@host:1080/token"
	settings := &connect.ProxySettings{
		Network: "socks5",
		Address: malformed,
	}

	// The slot hands out an endpoint, and the relay dial fails on the first write.
	endpoint, err := verifiedH3TestSlot(t, settings).packetConnFactory()(t.Context())
	if err != nil {
		t.Fatalf("slot refused an endpoint: %v", err)
	}
	defer endpoint.Close()
	_, err = endpoint.WriteTo([]byte("x"), &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 443})
	if err == nil {
		t.Fatal("expected error from malformed address, got nil")
	}
	for _, leak := range []string{"alice", "secret", "token"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("h3 packet conn factory error leaks %q: %v", leak, err)
		}
	}
}

// Errors from resolveClaimCredential formatting store keys must not leak credentials.
func TestClaimCredentialStoreKeyErrorsAreRedacted(t *testing.T) {
	withTempHome(t)
	malformed := "host:1080;password=secret"
	_, err := resolveClaimCredential(docopt.Opts{"--store-client": malformed})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	for _, leak := range []string{"secret", "password", "1080;"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("claim credential error leaks %q: %v", leak, err)
		}
	}
}
