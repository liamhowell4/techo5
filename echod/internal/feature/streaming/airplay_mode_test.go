package streaming

import (
	"strings"
	"testing"
)

// A classic build writes exactly what it always did: the service type setting is not there, and the
// receiver listens on the classic port. This is the test that keeps a stock image stock.
func TestShairportConfIsClassicWhenNotAsked(t *testing.T) {
	was := airPlay2Wanted
	airPlay2Wanted = func() bool { return false }
	defer func() { airPlay2Wanted = was }()

	conf := shairportConf("Kitchen", "/run/meta")
	if strings.Contains(conf, "service_type") {
		t.Errorf("a classic configuration asks for a service type:\n%s", conf)
	}
	if !strings.Contains(conf, "port = 5000;") {
		t.Errorf("a classic configuration is not on port 5000:\n%s", conf)
	}
}
