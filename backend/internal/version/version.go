package version

// Metadata holds build-time release information mirroring root .codedock.json.
// Values may be overridden in CI via -ldflags.
var (
	Name         = "codedock"
	Version      = "0.1.0"
	Revision     = ""
	BuildTime    = ""
	Channel      = "alpha"
	MinGoVersion = "1.26.0"
)

// Info returns a snapshot of the binary's release metadata.
type Info struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	Revision     string `json:"revision,omitempty"`
	BuildTime    string `json:"buildTime,omitempty"`
	Channel      string `json:"channel"`
	MinGoVersion string `json:"minGoVersion"`
}

// Current returns the populated release metadata snapshot.
func Current() Info {
	return Info{
		Name:         Name,
		Version:      Version,
		Revision:     Revision,
		BuildTime:    BuildTime,
		Channel:      Channel,
		MinGoVersion: MinGoVersion,
	}
}
