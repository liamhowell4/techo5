package config

// Streaming is the device as a speaker other apps play to (feature/streaming): AirPlay from an
// iPhone, iPad or Mac, and Spotify Connect from the Spotify app. Both are off on a new device: each
// runs a program that listens on the network while it is on.
type Streaming struct {
	AirPlay bool `json:"airplay,omitempty"`
	Spotify bool `json:"spotify,omitempty"`

	// AirPlay2 asks for AirPlay 2 rather than classic AirPlay, where the build carries it (the airplay2
	// build tag and the NQPTP it needs). Off on a new device, and absent from images built without it:
	// the two are the same AirPlay switch, one serving a newer protocol.
	AirPlay2 bool `json:"airplay2,omitempty"`

	// DLNA makes the device a DLNA renderer (feature/dlna): apps and music servers on the network send
	// it songs. Off on a new device, as the others are.
	DLNA bool `json:"dlna,omitempty"`

	// DLNAID is the renderer's UPnP id, made at random the first time it is needed and kept, so a
	// controller knows the device again and nothing about the device can be read from it.
	DLNAID string `json:"dlna_id,omitempty"`
}

type StreamingWriter struct{ st *Store }

func (w StreamingWriter) AirPlay(v bool) error {
	return w.st.Update(func(c *Config) { c.Streaming.AirPlay = v })
}

func (w StreamingWriter) AirPlay2(v bool) error {
	return w.st.Update(func(c *Config) { c.Streaming.AirPlay2 = v })
}

func (w StreamingWriter) DLNAID(v string) error {
	return w.st.Update(func(c *Config) { c.Streaming.DLNAID = v })
}

func (w StreamingWriter) DLNA(v bool) error {
	return w.st.Update(func(c *Config) { c.Streaming.DLNA = v })
}

func (w StreamingWriter) Spotify(v bool) error {
	return w.st.Update(func(c *Config) { c.Streaming.Spotify = v })
}
