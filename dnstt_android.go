//go:build android

package libXray

import (
	"errors"
	"sync"

	dnstt "www.bamsoftware.com/git/dnstt.git/mobile"
)

var (
	dnsttMu         sync.Mutex
	dnsttClient     *dnstt.DnsttClient
	dnsttController DialerController
)

func setDnsttProtectController(c DialerController) {
	dnsttMu.Lock()
	dnsttController = c
	dnsttMu.Unlock()
}

func startDnstt(req DnsttStartRequest) error {
	dnsttMu.Lock()
	defer dnsttMu.Unlock()

	if dnsttClient != nil && dnsttClient.IsRunning() {
		return errors.New("DNSTT is already running")
	}
	if dnsttController == nil {
		return errors.New("Android socket protection is not registered")
	}

	client, err := dnstt.NewClient(
		req.DNSServer,
		req.TunnelDomain,
		req.PublicKey,
		req.ListenAddr,
	)
	if err != nil {
		return err
	}

	client.SetProtectSocket(func(fd int) bool {
		return dnsttController.ProtectFd(fd)
	})

	if err := client.Start(); err != nil {
		return err
	}

	dnsttClient = client
	return nil
}

func stopDnstt() error {
	dnsttMu.Lock()
	defer dnsttMu.Unlock()

	if dnsttClient != nil {
		dnsttClient.Stop()
		dnsttClient = nil
	}
	return nil
}
