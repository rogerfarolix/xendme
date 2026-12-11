// Package reseau trouve l'adresse du PC sur le réseau local.
package reseau

import (
	"errors"
	"net"
)

// IPLocale renvoie l'adresse IPv4 privée du PC sur le Wi-Fi ou le réseau filaire.
// Aucune donnée n'est envoyée : la connexion UDP sert seulement à demander au système
// quelle interface il utiliserait pour sortir.
func IPLocale() (net.IP, error) {
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		ip := c.LocalAddr().(*net.UDPAddr).IP
		c.Close()
		if Privee(ip) {
			return ip, nil
		}
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		adrs, _ := ifc.Addrs()
		for _, a := range adrs {
			if n, ok := a.(*net.IPNet); ok && Privee(n.IP) {
				return n.IP.To4(), nil
			}
		}
	}
	return nil, errors.New("aucun réseau local trouvé : connecte le PC au Wi-Fi")
}

// Privee dit si l'adresse est une IPv4 de réseau local (10/8, 172.16/12, 192.168/16).
func Privee(ip net.IP) bool {
	ip4 := ip.To4()
	return ip4 != nil && ip4.IsPrivate()
}
