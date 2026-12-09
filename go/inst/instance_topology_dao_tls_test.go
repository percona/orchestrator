package inst

import (
	"reflect"
	"strings"
	"testing"
)

func newTLSTestInstance(version string) *Instance {
	return &Instance{Version: version, QSP: GetQueryStringProvider(version)}
}

func TestMasterTLSFromServerConfigParams(t *testing.T) {
	opts := replicationTLSOptions{
		CA:               "/etc/mysql/ssl/ca.pem",
		Cert:             "/etc/mysql/ssl/client-cert.pem",
		Key:              "/etc/mysql/ssl/client-key.pem",
		VerifyServerCert: true,
		Cipher:           "ECDHE-RSA-AES256-GCM-SHA384",
		TLSVersion:       "TLSv1.3",
	}
	params, args := masterTLSFromServerConfigParams(newTLSTestInstance("8.4.8"), opts)

	expectedParams := []string{
		"source_ssl = 1",
		"source_ssl_ca = ?",
		"source_ssl_capath = ?",
		"source_ssl_cert = ?",
		"source_ssl_key = ?",
		"source_ssl_crl = ?",
		"source_ssl_crlpath = ?",
		"source_ssl_verify_server_cert = ?",
		"source_ssl_cipher = ?",
		"source_tls_version = ?",
		"source_tls_ciphersuites = ?",
	}
	expectedArgs := []interface{}{
		"/etc/mysql/ssl/ca.pem", "", "/etc/mysql/ssl/client-cert.pem", "/etc/mysql/ssl/client-key.pem", "", "",
		1, "ECDHE-RSA-AES256-GCM-SHA384", "TLSv1.3", nil,
	}
	if !reflect.DeepEqual(params, expectedParams) {
		t.Fatalf("params:\n got %q\nwant %q", params, expectedParams)
	}
	if !reflect.DeepEqual(args, expectedArgs) {
		t.Fatalf("args:\n got %#v\nwant %#v", args, expectedArgs)
	}
	// Each placeholder has exactly one argument.
	if n := strings.Count(strings.Join(params, ", "), "?"); n != len(args) {
		t.Fatalf("%d placeholders, %d args", n, len(args))
	}
}

func TestMasterTLSFromServerConfigParamsNoVerify(t *testing.T) {
	_, args := masterTLSFromServerConfigParams(newTLSTestInstance("8.4.8"), replicationTLSOptions{})
	expectedArgs := []interface{}{"", "", "", "", "", "", 0, "", "", nil}
	if !reflect.DeepEqual(args, expectedArgs) {
		t.Fatalf("args:\n got %#v\nwant %#v", args, expectedArgs)
	}
}

func TestMasterTLSFromServerConfigParamsVersionOptions(t *testing.T) {
	tests := []struct {
		version              string
		tlsVersion, suites   bool
		expectedOptionsCount int
	}{
		{"8.4.8", true, true, 11},
		{"8.0.36-28", true, true, 11},
		{"8.0.19", true, true, 11},
		{"8.0.18", true, false, 10},
		{"5.7.10-log", true, false, 10},
		{"5.7.9", false, false, 9},
		{"10.6.12-MariaDB", false, false, 9},
	}
	for _, tt := range tests {
		params, args := masterTLSFromServerConfigParams(newTLSTestInstance(tt.version), replicationTLSOptions{})
		joined := strings.Join(params, ", ")
		hasTLSVersion := strings.Contains(joined, "tls_version")
		hasSuites := strings.Contains(joined, "tls_ciphersuites")
		if hasTLSVersion != tt.tlsVersion || hasSuites != tt.suites || len(params) != tt.expectedOptionsCount || len(args) != len(params)-1 {
			t.Errorf("%s: tls_version=%t tls_ciphersuites=%t options=%d args=%d; want %t %t %d %d",
				tt.version, hasTLSVersion, hasSuites, len(params), len(args), tt.tlsVersion, tt.suites, tt.expectedOptionsCount, tt.expectedOptionsCount-1)
		}
	}
}

func TestMySQLVersionAtLeast(t *testing.T) {
	tests := []struct {
		version string
		want    bool
	}{
		{"8.0.19", true},
		{"8.0.20", true},
		{"8.0.36-28", true},
		{"8.4.0", true},
		{"9.1.0", true},
		{"8.0.18", false},
		{"5.7.44-log", false},
		{"8.0", false},
		{"", false},
		{"unknown", false},
	}
	for _, tt := range tests {
		if got := mysqlVersionAtLeast(tt.version, 8, 0, 19); got != tt.want {
			t.Errorf("mysqlVersionAtLeast(%q, 8.0.19) = %t, want %t", tt.version, got, tt.want)
		}
	}
}

func TestReplicationClientCertificate(t *testing.T) {
	tests := []struct {
		name      string
		creds     *ReplicationCredentials
		cert, key string
		ok        bool
	}{
		{"no credentials", nil, "", "", false},
		{"user only", &ReplicationCredentials{User: "repl"}, "", "", false},
		{"certificate without key", &ReplicationCredentials{User: "repl", SSLCert: "/c.pem"}, "", "", false},
		{"key without certificate", &ReplicationCredentials{User: "repl", SSLKey: "/k.pem"}, "", "", false},
		{"certificate and key", &ReplicationCredentials{User: "repl", SSLCaCert: "/ca.pem", SSLCert: "/c.pem", SSLKey: "/k.pem"}, "/c.pem", "/k.pem", true},
	}
	for _, tt := range tests {
		cert, key, ok := replicationClientCertificate(tt.creds)
		if cert != tt.cert || key != tt.key || ok != tt.ok {
			t.Errorf("%s: got (%q, %q, %t), want (%q, %q, %t)", tt.name, cert, key, ok, tt.cert, tt.key, tt.ok)
		}
	}
}
