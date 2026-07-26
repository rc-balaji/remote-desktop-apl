package lanid

import "testing"

func TestRoundTrip(t *testing.T) {
	cases := []string{"10.67.44.83", "192.168.56.1", "172.20.4.25", "100.100.10.20", "169.254.12.3"}
	seen := map[string]bool{}
	for _, ip := range cases {
		id, err := EncodeIPv4(ip)
		if err != nil {
			t.Fatalf("encode %s: %v", ip, err)
		}
		if len(id) != Digits || !Validate(id) {
			t.Fatalf("invalid generated ID %q", id)
		}
		if seen[id] {
			t.Fatalf("collision for %s: %s", ip, id)
		}
		seen[id] = true
		got, err := DecodeIPv4(Format(id))
		if err != nil {
			t.Fatalf("decode %s: %v", id, err)
		}
		if got != ip {
			t.Fatalf("roundtrip: got %s want %s", got, ip)
		}
	}
}

func TestFormattingVariants(t *testing.T) {
	id, _ := EncodeIPv4("10.67.44.83")
	variants := []string{id, Format(id), "DEXK-" + id[0:3] + "-" + id[3:6] + "-" + id[6:9] + "-" + id[9:12]}
	for _, v := range variants {
		got, err := DecodeIPv4(v)
		if err != nil || got != "10.67.44.83" {
			t.Fatalf("variant %q => %q, %v", v, got, err)
		}
	}
}

func TestRejectsPublicAndTypos(t *testing.T) {
	if _, err := EncodeIPv4("8.8.8.8"); err == nil {
		t.Fatal("public IP should be rejected")
	}
	id, _ := EncodeIPv4("192.168.1.10")
	bad := id[:11] + "9"
	if bad == id {
		bad = id[:11] + "8"
	}
	if Validate(bad) {
		t.Fatal("bad checksum accepted")
	}
}

func TestLargePrivateSampleHasNoCollisionsAndRoundTrips(t *testing.T) {
	seen := make(map[string]string, 25000)
	for a := 1; a <= 100; a++ {
		for b := 1; b <= 250; b++ {
			ip := "10." + itoa(a) + "." + itoa(b) + "." + itoa((a*b)%253+1)
			id, err := EncodeIPv4(ip)
			if err != nil {
				t.Fatalf("encode %s: %v", ip, err)
			}
			if previous, exists := seen[id]; exists {
				t.Fatalf("collision: %s and %s => %s", previous, ip, id)
			}
			seen[id] = ip
			decoded, err := DecodeIPv4(id)
			if err != nil || decoded != ip {
				t.Fatalf("roundtrip %s => %s (%v)", ip, decoded, err)
			}
		}
	}
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
