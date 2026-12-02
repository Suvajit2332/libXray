//go:build !android

package libXray

import "errors"

func startDnstt(req DnsttStartRequest) error {
	return errors.New("DNSTT is supported only on Android")
}

func stopDnstt() error {
	return nil
}
