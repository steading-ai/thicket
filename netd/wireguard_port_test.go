package main

import (
	"io"
	"log"
	"testing"
)

// A router can forward only a port that stays put, so netd passes the one
// it is given to tsnet, and zero, the default, leaves tsnet to pick one.
func TestWireGuardPortReachesTSNet(t *testing.T) {
	cfg := &Config{Hostname: "h", Tag: "tag:thicket-h", StateDir: t.TempDir()}
	logf := log.New(io.Discard, "", 0)

	if got := newTSNet(cfg, "", 41670, logf).Port; got != 41670 {
		t.Errorf("Port = %d, want 41670", got)
	}
	if got := newTSNet(cfg, "", 0, logf).Port; got != 0 {
		t.Errorf("Port = %d, want 0 so tsnet picks one", got)
	}
}

func TestWireGuardPortRefusesWhatIsNotAPort(t *testing.T) {
	for _, n := range []uint{0, 41670, 65535} {
		if got, err := wireguardPort(n); err != nil || uint(got) != n {
			t.Errorf("wireguardPort(%d) = %d, %v; want %d, nil", n, got, err, n)
		}
	}
	if _, err := wireguardPort(65536); err == nil {
		t.Error("wireguardPort(65536) accepted, want error")
	}
}
