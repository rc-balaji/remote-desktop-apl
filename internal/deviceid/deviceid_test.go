package deviceid

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func TestDeviceID(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := DeviceIDFromPublicKey(pub)
	if len(id) != 12 || !Validate(id) {
		t.Fatalf("invalid id %q", id)
	}
	if Normalize(Format(id)) != id {
		t.Fatalf("format mismatch")
	}
}
