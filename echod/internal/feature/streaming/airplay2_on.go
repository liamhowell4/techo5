//go:build airplay2

package streaming

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/lib/safe"
)

// AirPlay 2 is a build-time choice: the image must carry a shairport-sync built with --with-airplay-2
// and NQPTP, neither of which Alpine's package provides. See experiments/airplay2-build/ in the
// project repo for the pair, and docs/08-airplay2-implementation-plan.md for why it is staged.
const airPlay2 = true

// airPlayPort2 is AirPlay 2's own default, and the port both reference receivers advertise on. The
// classic value is 5000; inheriting it here would work but would make the Echo the odd one out.
const airPlayPort2 = 7000

// nqptpPath is where the image puts NQPTP (build-airplay2.sh).
const nqptpPath = "/usr/bin/nqptp"

// nqptpControlPort is NQPTP's control port. shairport-sync sends it a "T" to get the shared-memory
// interface made, and listens nowhere else that matters here: it binds 9000 on the device, which the
// firewall keeps off the network (lo is the only user).
const nqptpControlPort = 9000

// companionsInstalled is whether this image carries what AirPlay 2 needs beside shairport-sync.
func companionsInstalled() bool {
	_, err := os.Stat(nqptpPath)
	return err == nil
}

// startCompanions runs NQPTP until the returned function is called. It must be up before
// shairport-sync starts: shairport-sync probes for it for half a second and, with service_type
// "auto", quietly becomes a classic receiver when the probe fails. The wait here is generous because
// it costs nothing when NQPTP is quick and everything when it is slow.
func startCompanions(ctx context.Context, name string) func() {
	cctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	safe.Go("nqptp", func() {
		defer close(done)
		supervise(cctx, program{name: "nqptp", path: nqptpPath})
	})
	if !waitForNQPTP(cctx, 5*time.Second) && cctx.Err() == nil {
		// shairport-sync is told service_type = "airplay2", so it will exit rather than serve classic.
		slog.Error("streaming: NQPTP did not come up; AirPlay 2 will fail loudly rather than fall back")
	}
	return func() {
		cancel()
		<-done
	}
}

// waitForNQPTP is whether NQPTP is listening on its control port within the time given.
func waitForNQPTP(ctx context.Context, within time.Duration) bool {
	end := time.Now().Add(within)
	for time.Now().Before(end) {
		if nqptpListening() {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(100 * time.Millisecond):
		}
	}
	return nqptpListening()
}

// nqptpListening reads the bound UDP sockets rather than dialling: a UDP connect succeeds whether or
// not anything is there, so a dial would answer the wrong question.
func nqptpListening() bool {
	for _, f := range []string{"/proc/net/udp", "/proc/net/udp6"} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		lines := strings.Split(string(b), "\n")
		for _, line := range lines[1:] {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			local := strings.SplitN(fields[1], ":", 2)
			if len(local) != 2 {
				continue
			}
			if p, err := strconv.ParseUint(local[1], 16, 16); err == nil && int(p) == nqptpControlPort {
				return true
			}
		}
	}
	return false
}
