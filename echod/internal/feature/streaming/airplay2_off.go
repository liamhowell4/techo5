//go:build !airplay2

package streaming

import "context"

// The stock build: a classic AirPlay receiver, as upstream ships it. airPlay2 is false so that the
// configuration written for shairport-sync says nothing about the service type, and no companion is
// started.
const airPlay2 = false

// airPlayPort2 has no meaning in a classic build: there is no AirPlay 2 to ask for.
const airPlayPort2 = 5000

// companionsInstalled is whether the image carries what AirPlay 2 needs: nothing extra, here.
func companionsInstalled() bool { return true }

// startCompanions starts nothing and returns what stops it, which is nothing.
func startCompanions(context.Context, string) func() { return func() {} }
