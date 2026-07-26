package deviceid

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Identity is a persistent device identity. Device IDs are derived from the
// public key and contain a Luhn check digit. The ID is intentionally not
// reversible to an IP address: network addresses change and should not be
// disclosed by a public identifier. A relay directory maps the stable ID to a
// currently connected host.
type Identity struct {
	DeviceID   string             `json:"deviceId"`
	PublicKey  ed25519.PublicKey  `json:"-"`
	PrivateKey ed25519.PrivateKey `json:"-"`
	CreatedAt  time.Time          `json:"createdAt"`
}

type diskIdentity struct {
	DeviceID   string    `json:"deviceId"`
	PublicKey  string    `json:"publicKey"`
	PrivateKey string    `json:"privateKey"`
	CreatedAt  time.Time `json:"createdAt"`
}

func LoadOrCreate(path string) (*Identity, error) {
	if b, err := os.ReadFile(path); err == nil {
		var d diskIdentity
		if err := json.Unmarshal(b, &d); err == nil {
			pub, pubErr := base64.RawStdEncoding.DecodeString(d.PublicKey)
			priv, privErr := base64.RawStdEncoding.DecodeString(d.PrivateKey)
			if pubErr == nil && privErr == nil && len(pub) == ed25519.PublicKeySize && len(priv) == ed25519.PrivateKeySize {
				id := DeviceIDFromPublicKey(pub)
				if d.DeviceID == id && Validate(id) {
					return &Identity{DeviceID: id, PublicKey: ed25519.PublicKey(pub), PrivateKey: ed25519.PrivateKey(priv), CreatedAt: d.CreatedAt}, nil
				}
			}
		}
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	i := &Identity{DeviceID: DeviceIDFromPublicKey(pub), PublicKey: pub, PrivateKey: priv, CreatedAt: time.Now().UTC()}
	if err := i.Save(path); err != nil {
		return nil, err
	}
	return i, nil
}

func (i *Identity) Save(path string) error {
	if i == nil || len(i.PublicKey) != ed25519.PublicKeySize || len(i.PrivateKey) != ed25519.PrivateKeySize {
		return errors.New("invalid identity")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	d := diskIdentity{DeviceID: i.DeviceID, PublicKey: base64.RawStdEncoding.EncodeToString(i.PublicKey), PrivateKey: base64.RawStdEncoding.EncodeToString(i.PrivateKey), CreatedAt: i.CreatedAt}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// DeviceIDFromPublicKey creates an 11-digit payload plus one Luhn check digit.
func DeviceIDFromPublicKey(pub []byte) string {
	sum := sha256.Sum256(pub)
	var n uint64
	for _, b := range sum[:8] {
		n = (n << 8) | uint64(b)
	}
	payload := fmt.Sprintf("%011d", n%100_000_000_000)
	return payload + string('0'+byte(luhnCheckDigit(payload)))
}

func Validate(raw string) bool {
	digits := Normalize(raw)
	if len(digits) != 12 {
		return false
	}
	return luhnValid(digits)
}

func Normalize(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func Format(raw string) string {
	d := Normalize(raw)
	if len(d) != 12 {
		return d
	}
	return d[0:3] + " " + d[3:6] + " " + d[6:9] + " " + d[9:12]
}

func luhnCheckDigit(payload string) int {
	sum := 0
	parity := (len(payload) + 1) % 2
	for i, r := range payload {
		d := int(r - '0')
		if i%2 == parity {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return (10 - sum%10) % 10
}

func luhnValid(value string) bool {
	sum := 0
	parity := len(value) % 2
	for i, r := range value {
		if r < '0' || r > '9' {
			return false
		}
		d := int(r - '0')
		if i%2 == parity {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return sum%10 == 0
}

func (i *Identity) Sign(message []byte) string {
	return base64.RawStdEncoding.EncodeToString(ed25519.Sign(i.PrivateKey, message))
}

func Verify(publicKeyB64, signatureB64 string, message []byte) (ed25519.PublicKey, error) {
	pub, err := base64.RawStdEncoding.DecodeString(publicKeyB64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("invalid public key")
	}
	sig, err := base64.RawStdEncoding.DecodeString(signatureB64)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, errors.New("invalid signature")
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), message, sig) {
		return nil, errors.New("signature verification failed")
	}
	return ed25519.PublicKey(pub), nil
}

func PublicKeyString(pub ed25519.PublicKey) string { return base64.RawStdEncoding.EncodeToString(pub) }
