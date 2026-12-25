package ssh

import (
	"slices"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestSupportsHybridMLKEMKeyExchange(t *testing.T) {
	algos := ssh.SupportedAlgorithms().KeyExchanges
	if !slices.Contains(algos, ssh.KeyExchangeMLKEM768X25519) {
		t.Fatalf("expected SSH key exchanges to include %s, got %v", ssh.KeyExchangeMLKEM768X25519, algos)
	}
}
