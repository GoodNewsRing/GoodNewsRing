package utils

import (
	"net/http"
	"testing"
	"time"
)

func TestNewHTTPClient_TLSVerificationEnabledByDefault(t *testing.T) {
	client := NewHTTPClient("https://example.com", time.Second)

	transport, ok := client.Client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("expected *http.Transport, got %T", client.Client.Transport)
	}
	if transport.TLSClientConfig == nil {
		t.Fatal("expected TLS config to be initialized")
	}
	if transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("expected TLS verification to be enabled by default")
	}
}

func TestSetInsecureSkipVerify(t *testing.T) {
	client := NewHTTPClient("https://example.com", time.Second)

	client.SetInsecureSkipVerify(true)
	transport := client.Client.Transport.(*http.Transport)
	if !transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("expected InsecureSkipVerify to be true after enabling")
	}

	client.SetInsecureSkipVerify(false)
	if transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("expected InsecureSkipVerify to be false after disabling")
	}
}
