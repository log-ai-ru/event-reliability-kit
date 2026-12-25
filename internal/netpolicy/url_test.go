package netpolicy

import (
	"strings"
	"testing"
)

func TestParseDestination(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr bool
		host    string
		port    string
	}{
		{"http default port", "http://localhost/path", false, "localhost", "80"},
		{"https default port", "https://example.com", false, "example.com", "443"},
		{"explicit port", "http://localhost:8080", false, "localhost", "8080"},
		{"uppercase hostname", "http://LOCALHOST/", false, "localhost", "80"},
		{"trailing root dot", "http://localhost./", false, "localhost", "80"},
		{"double trailing dot", "http://localhost../", true, "", ""},
		{"double trailing dot FQDN", "http://example.com../", true, "", ""},
		{"root-only hostname", "http://./", true, "", ""},
		{"trailing dot FQDN", "http://example.com./", false, "example.com", "80"},

		{"IPv4", "http://127.0.0.1", false, "127.0.0.1", "80"},
		{"IPv6", "http://[::1]:8080", false, "::1", "8080"},
		{"IPv4 mapped IPv6", "http://[::ffff:192.0.2.1]", false, "192.0.2.1", "80"},
		{"IPv4 leading zero", "http://192.168.001.1", true, "", ""},
		{"IPv4 octet overflow", "http://256.1.1.1", true, "", ""},
		{"IPv4 missing octet", "http://192.168.1", true, "", ""},
		{"IPv6 zone", "http://[fe80::1%25en0]", true, "", ""},
		{"IPv6 raw zone", "http://[fe80::1%en0]", true, "", ""},
		{"malformed IPv6", "http://[:::1]", true, "", ""},
		{"missing scheme", "localhost:8080", true, "", ""},
		{"unsupported scheme", "ftp://localhost", true, "", ""},
		{"userinfo", "http://user@localhost", true, "", ""},
		{"fragment", "http://localhost/#fragment", true, "", ""},
		{"backslash", "http://localhost\\@example.com", true, "", ""},
		{"encoded host", "http://%6cocalhost", true, "", ""},
		{"unicode hostname", "http://münich.example", true, "", ""},
		{"invalid port", "http://localhost:99999", true, "", ""},
		{"port with plus sign", "http://localhost:+80", true, "", ""},
		{"port with leading zero", "http://localhost:080", false, "localhost", "80"},
		{"negative port", "http://localhost:-1", true, "", ""},
		{"port with letters", "http://localhost:80abc", true, "", ""},

		{"empty port", "http://localhost:", true, "", ""},
		{"invalid label", "http://bad_name.example", true, "", ""},
		{"double dot", "http://bad..name.example", true, "", ""},
		{"leading dot", "http://.example.com", true, "", ""},
		{"leading hyphen", "http://-bad.example", true, "", ""},
		{"hostname too long", "http://" + strings.Repeat("a", 64) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 63) + ".example", true, "", ""},

		{"short IPv4", "http://127.1", true, "", ""},
		{"decimal IPv4 integer", "http://2130706433", true, "", ""},
		{"octal-like IPv4", "http://0177.0.0.1", true, "", ""},
		{"hexadecimal IPv4", "http://0x7f000001", true, "", ""},
		{"mixed hexadecimal IPv4", "http://127.0x0.0.1", true, "", ""},
		{"hexadecimal IPv4 components", "http://0x7f.0.0.1", true, "", ""},
		{"uppercase hexadecimal IPv4", "http://0X7F000001", true, "", ""},
		{"hexadecimal IPv4 with leading zeros", "http://0x007f000001", true, "", ""},
		{"uppercase mixed hexadecimal IPv4", "http://127.0X0.0.1", true, "", ""},
		{"invalid hex hostname", "http://0xgg.example", false, "0xgg.example", "80"},
		{"hex-like DNS label", "http://0x7f.example", false, "0x7f.example", "80"},
		{"hex-like DNS labels", "http://dead.beef.example", false, "dead.beef.example", "80"},
		{"five-part IPv4", "http://127.0.0.1.1", true, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDestination(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseDestination() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got.Host() != tt.host || got.Port() != tt.port {
				t.Fatalf("got host=%q port=%q, want host=%q port=%q",
					got.Host(), got.Port(), tt.host, tt.port)
			}
		})
	}
}
