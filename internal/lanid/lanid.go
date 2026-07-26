// Package lanid converts a local IPv4 address into a short, human-friendly,
// reversible numeric identifier. It is intentionally an address codec, not a
// cryptographic identity and not a security boundary. The one-time PIN and
// visible host approval remain mandatory.
package lanid

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

const (
	VersionDigit = byte('3')
	Digits       = 12
	DefaultPort  = 45911
)

var roundKeys = [...]uint16{0xA3B1, 0xC6EF, 0x91D7, 0x5B2D, 0xE37A, 0x4F19}

// EncodeIPv4 returns a 12-digit LAN ID (formatted as four groups of three).
// The first digit identifies the codec version, the middle ten digits are a
// collision-free permutation of the 32-bit IPv4 address, and the last digit
// is a Luhn check digit.
func EncodeIPv4(raw string) (string, error) {
	ip := net.ParseIP(strings.TrimSpace(raw)).To4()
	if ip == nil {
		return "", errors.New("LAN ID requires an IPv4 address")
	}
	if !IsLocalIPv4(ip) {
		return "", errors.New("LAN ID is available only for private, shared, or link-local IPv4 addresses")
	}
	plain := binary.BigEndian.Uint32(ip)
	encoded := permute32(plain)
	payload := string(VersionDigit) + fmt.Sprintf("%010d", uint64(encoded))
	return payload + string('0'+byte(luhnCheckDigit(payload))), nil
}

// DecodeIPv4 converts a valid LAN ID back to its IPv4 address. Spaces,
// hyphens, dots and the optional DEXK prefix are ignored.
func DecodeIPv4(raw string) (string, error) {
	digits := Normalize(raw)
	if len(digits) != Digits {
		return "", fmt.Errorf("LAN ID must contain %d digits", Digits)
	}
	if digits[0] != VersionDigit {
		return "", errors.New("unsupported LAN ID version")
	}
	if !luhnValid(digits) {
		return "", errors.New("LAN ID checksum is invalid")
	}
	n, err := strconv.ParseUint(digits[1:11], 10, 32)
	if err != nil {
		return "", errors.New("LAN ID payload is invalid")
	}
	plain := unpermute32(uint32(n))
	ip := make(net.IP, net.IPv4len)
	binary.BigEndian.PutUint32(ip, plain)
	if !IsLocalIPv4(ip) {
		return "", errors.New("LAN ID does not resolve to a local IPv4 address")
	}
	return ip.String(), nil
}

func Validate(raw string) bool {
	_, err := DecodeIPv4(raw)
	return err == nil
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
	if len(d) != Digits {
		return d
	}
	return d[0:3] + " " + d[3:6] + " " + d[6:9] + " " + d[9:12]
}

// IsLocalIPv4 accepts RFC1918, RFC6598 shared address space, and IPv4
// link-local addresses. Loopback, multicast, unspecified, and public
// addresses are intentionally excluded from the local-only ID feature.
func IsLocalIPv4(ip net.IP) bool {
	v4 := ip.To4()
	if v4 == nil || v4.IsUnspecified() || v4.IsLoopback() || v4.IsMulticast() {
		return false
	}
	if v4.IsPrivate() || v4.IsLinkLocalUnicast() {
		return true
	}
	// RFC 6598 shared address space 100.64.0.0/10 (common in VPN/CGNAT labs).
	return v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127
}

func permute32(value uint32) uint32 {
	left, right := uint16(value>>16), uint16(value)
	for _, key := range roundKeys {
		left, right = right, left^roundFunction(right, key)
	}
	return uint32(left)<<16 | uint32(right)
}

func unpermute32(value uint32) uint32 {
	left, right := uint16(value>>16), uint16(value)
	for i := len(roundKeys) - 1; i >= 0; i-- {
		oldRight := left
		oldLeft := right ^ roundFunction(oldRight, roundKeys[i])
		left, right = oldLeft, oldRight
	}
	return uint32(left)<<16 | uint32(right)
}

func roundFunction(value, key uint16) uint16 {
	x := uint32(value) + uint32(key)
	x ^= x << 7
	x ^= x >> 9
	x *= 0x9E37
	x ^= x >> 16
	return uint16(x)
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
