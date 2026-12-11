package reseau

import (
	"net"
	"testing"
)

func TestPrivee(t *testing.T) {
	cas := map[string]bool{
		"192.168.1.20": true, "10.0.0.5": true, "172.16.3.4": true, "172.31.255.1": true,
		"172.32.0.1": false, "8.8.8.8": false, "127.0.0.1": false, "fd00::1": false,
	}
	for s, attendu := range cas {
		if got := Privee(net.ParseIP(s)); got != attendu {
			t.Errorf("Privee(%s) = %v, attendu %v", s, got, attendu)
		}
	}
}

func TestIPLocale(t *testing.T) {
	ip, err := IPLocale()
	if err != nil {
		t.Skip("pas de réseau local sur cette machine : ", err)
	}
	if !Privee(ip) {
		t.Fatalf("%s n'est pas une adresse privée", ip)
	}
}
