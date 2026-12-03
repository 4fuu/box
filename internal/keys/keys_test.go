package keys

import (
	"crypto/rsa"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestGenerateRSA(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ssh_host_rsa_key")
	line, err := GenerateRSA(path, "box-host")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(line, "ssh-rsa ") {
		t.Fatalf("line %q", line)
	}
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
	if err != nil {
		t.Fatal(err)
	}
	key, ok := pub.(ssh.CryptoPublicKey)
	if !ok {
		t.Fatalf("public key type %T", pub)
	}
	rsaKey, ok := key.CryptoPublicKey().(*rsa.PublicKey)
	if !ok {
		t.Fatalf("crypto key type %T", key.CryptoPublicKey())
	}
	if bits := rsaKey.N.BitLen(); bits < 4096 {
		t.Fatalf("RSA key size %d, want at least 4096", bits)
	}
	again, err := GenerateRSA(path, "box-host")
	if err != nil {
		t.Fatal(err)
	}
	same, err := Same(line, again)
	if err != nil || !same {
		t.Fatalf("reused key changed: %v", err)
	}
}

func TestGenerateReuses(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "k")
	a, err := Generate(path, "box")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(path, "box")
	if err != nil {
		t.Fatal(err)
	}
	same, err := Same(a, b)
	if err != nil || !same {
		t.Fatalf("reused key changed: %v", err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %o", fi.Mode().Perm())
	}
	if !strings.Contains(a, "ssh-ed25519") || !strings.HasSuffix(a, "\n") {
		t.Fatalf("line %q", a)
	}
	if strings.Count(a, "\n") != 1 {
		t.Fatalf("line %q", a)
	}
}
