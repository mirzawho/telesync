//go:build linux

package telemetry

import (
	"testing"
	"time"
)

func TestParseNetworkDeviceCountersAggregatesNonLoopbackInterfaces(t *testing.T) {
	raw := `Inter-|   Receive                                                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed
    lo: 9000 90 0 0 0 0 0 0 8000 80 0 0 0 0 0 0
  eth0: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0
  eth1: 3000 30 0 0 0 0 0 0 4000 40 0 0 0 0 0 0
`
	got, ok := parseNetworkDeviceCounters(raw)
	if !ok {
		t.Fatal("parseNetworkDeviceCounters reported no usable interfaces")
	}
	if got.rxBytes != 4000 || got.txBytes != 6000 {
		t.Fatalf("aggregate counters = RX %d TX %d, want RX 4000 TX 6000",
			got.rxBytes, got.txBytes)
	}
}

func TestParseNetworkDeviceCountersPreservesUnavailableData(t *testing.T) {
	for _, raw := range []string{
		"",
		"Inter-| Receive | Transmit\n face |bytes packets|bytes packets\n",
		"eth0: invalid 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0\n",
	} {
		if _, ok := parseNetworkDeviceCounters(raw); ok {
			t.Errorf("malformed/empty counters %q unexpectedly parsed", raw)
		}
	}
}

func TestParseNetworkDeviceInterfaceCountersKeepsNonLoopbackInterfacesSeparate(t *testing.T) {
	raw := `Inter-|   Receive                                                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed
    lo: 9000 90 0 0 0 0 0 0 8000 80 0 0 0 0 0 0
  eth0: 1000 10 0 0 0 0 0 0 2000 20 0 0 0 0 0 0
  eth1: 3000 30 0 0 0 0 0 0 4000 40 0 0 0 0 0 0
`
	got, ok := parseNetworkDeviceInterfaceCounters(raw)
	if !ok {
		t.Fatal("parseNetworkDeviceInterfaceCounters reported no usable interfaces")
	}
	if len(got) != 2 || got[0].name != "eth0" || got[0].rxBytes != 1_000 ||
		got[0].txBytes != 2_000 || got[1].name != "eth1" ||
		got[1].rxBytes != 3_000 || got[1].txBytes != 4_000 {
		t.Fatalf("interface counters = %+v, want distinct eth0/eth1 counters and no loopback", got)
	}
}

func TestNetworkRatesRequireTwoValidMonotonicSamples(t *testing.T) {
	previous := networkCounters{rxBytes: 100, txBytes: 250}
	current := networkCounters{rxBytes: 700, txBytes: 450}
	rx, tx := networkRates(previous, current, 2*time.Second)
	if rx == nil || *rx != 300 || tx == nil || *tx != 100 {
		t.Fatalf("rates = RX %v TX %v, want 300 and 100 B/s", rx, tx)
	}

	for _, test := range []struct {
		name    string
		next    networkCounters
		elapsed time.Duration
	}{
		{name: "counter reset", next: networkCounters{rxBytes: 50, txBytes: 500}, elapsed: time.Second},
		{name: "nonpositive interval", next: current, elapsed: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			rx, tx := networkRates(previous, test.next, test.elapsed)
			if rx != nil || (test.name == "nonpositive interval" && tx != nil) {
				t.Fatalf("invalid interval/reset rates = RX %v TX %v, want null invalid values", rx, tx)
			}
		})
	}
}
