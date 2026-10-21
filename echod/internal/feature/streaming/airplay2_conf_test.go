//go:build airplay2

package streaming

import (
	"strings"
	"testing"
)

// An AirPlay 2 build that has been switched on asks for AirPlay 2 by name and listens where AirPlay 2
// listens. "auto" is deliberately never written: it is the setting that becomes classic AirPlay in
// silence when NQPTP is missing.
func TestShairportConfAsksForAirPlay2(t *testing.T) {
	was := airPlay2Wanted
	airPlay2Wanted = func() bool { return true }
	defer func() { airPlay2Wanted = was }()

	conf := shairportConf("Kitchen", "/run/meta")
	if !strings.Contains(conf, `service_type = "airplay2";`) {
		t.Errorf("an AirPlay 2 configuration does not ask for AirPlay 2:\n%s", conf)
	}
	if strings.Contains(conf, `service_type = "auto"`) {
		t.Errorf("an AirPlay 2 configuration left the mode to chance:\n%s", conf)
	}
	if !strings.Contains(conf, "port = 7000;") {
		t.Errorf("an AirPlay 2 configuration is not on the AirPlay 2 port:\n%s", conf)
	}
}

// The build says it can, but the device has not been switched on: still classic.
func TestShairportConfStaysClassicWhenSwitchedOff(t *testing.T) {
	was := airPlay2Wanted
	airPlay2Wanted = func() bool { return false }
	defer func() { airPlay2Wanted = was }()

	if conf := shairportConf("Kitchen", "/run/meta"); strings.Contains(conf, "service_type") {
		t.Errorf("a switched-off device wrote an AirPlay 2 configuration:\n%s", conf)
	}
}
