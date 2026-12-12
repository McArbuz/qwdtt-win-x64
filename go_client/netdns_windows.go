//go:build windows

package main

// DNS текущей сети на Windows: адреса с поднятых интерфейсов (Ethernet,
// Wi-Fi, PPPoE и т.п.) через GetAdaptersAddresses. Это и есть «операторский
// DNS» для пресета -go-dns operator.
//
// Флаги: только SKIP_ANYCAST|SKIP_MULTICAST. Важно не ставить
// GAA_FLAG_SKIP_DNS_SERVER (0x0008) — иначе FirstDnsServerAddress пустой.

import (
	"net"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	gaaFlagSkipAnycast   = 0x0002
	gaaFlagSkipMulticast = 0x0004

	ifTypeLoopback = 24
	ifTypeTunnel   = 131

	netDNSBufStart = 64 * 1024
	netDNSBufMax   = 1024 * 1024
)

func networkDNS() []string {
	flags := uint32(gaaFlagSkipAnycast | gaaFlagSkipMulticast)
	size := uint32(netDNSBufStart)
	for attempt := 0; attempt < 4; attempt++ {
		buf := make([]byte, size)
		addrs := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		got := size
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, flags, 0, addrs, &got)
		if err == nil {
			return collectNetworkDNS(addrs)
		}
		if got <= size || got > netDNSBufMax {
			return nil
		}
		size = got
	}
	return nil
}

func collectNetworkDNS(addrs *windows.IpAdapterAddresses) []string {
	var out []string
	seen := map[string]bool{}
	for a := addrs; a != nil; a = a.Next {
		if a.OperStatus != windows.IfOperStatusUp || a.IfType == ifTypeLoopback || a.IfType == ifTypeTunnel {
			continue
		}
		for dns := a.FirstDnsServerAddress; dns != nil; dns = dns.Next {
			ip := dns.Address.IP()
			if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() {
				continue
			}
			// fec0::/10 — устаревшие site-local «заглушки» Windows,
			// которые не резолвят ничего полезного.
			if ip.To4() == nil && strings.HasPrefix(strings.ToLower(ip.String()), "fec0:") {
				continue
			}
			addr := net.JoinHostPort(ip.String(), "53")
			if !seen[addr] {
				seen[addr] = true
				out = append(out, addr)
			}
		}
	}
	return out
}
