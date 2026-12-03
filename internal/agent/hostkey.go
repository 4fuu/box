package agent

import (
	"crypto/rsa"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
)

const minRSAHostKeyBits = 3072

type hostKeyCandidate struct {
	path string
	rsa  bool
}

// hostKey returns the sshd host key reported to the server. An RSA key is
// preferred so the splice can negotiate rsa-sha2-512; Ed25519 is the fallback.
func hostKey() string {
	line, _, err := preferredHostKey()
	if err != nil {
		return ""
	}
	return line
}

func preferredHostKey() (string, string, error) {
	fallback := sshHostPub
	candidates := []hostKeyCandidate{{
		path: filepath.Join(filepath.Dir(fallback), "ssh_host_rsa_key.pub"),
		rsa:  true,
	}}
	if candidates[0].path != fallback {
		candidates = append(candidates, hostKeyCandidate{path: fallback})
	}
	var lastErr error
	for _, candidate := range candidates {
		raw, err := os.ReadFile(candidate.path)
		if err != nil {
			lastErr = err
			continue
		}
		line := strings.TrimSpace(string(raw))
		pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
		if err != nil {
			lastErr = fmt.Errorf("%s is not usable: %v", candidate.path, err)
			continue
		}
		if candidate.rsa && !strongRSA(pub) {
			lastErr = fmt.Errorf("%s is not an RSA host key of at least %d bits",
				candidate.path, minRSAHostKeyBits)
			continue
		}
		return line, candidate.path, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no sshd host key")
	}
	return "", fallback, lastErr
}

func strongRSA(pub ssh.PublicKey) bool {
	key, ok := pub.(ssh.CryptoPublicKey)
	if !ok {
		return false
	}
	rsaKey, ok := key.CryptoPublicKey().(*rsa.PublicKey)
	return ok && rsaKey.N.BitLen() >= minRSAHostKeyBits
}
