package version

import (
	_ "embed"

	"github.com/aserto-dev/topaz/internal/version"
)

const (
	name string = "topazd"
	desc string = "Topaz Authorization Service"
	url  string = "https://topaz-authz.com"
)

//go:embed topazd.txt
var asciiArt string

// values set by linker using ldflag -X.
//
//nolint:gochecknoglobals // set by linker
var (
	ver     string
	commit  string
	date    string
	builder string
)

func GetVersionInfo() *version.Info {
	v := version.GetVersionInfo(
		version.WithName(name),
		version.WithDesc(desc),
		version.WithURL(url),
		version.WithAsciiArt(asciiArt),
		version.WithVersion(ver),
		version.WithCommit(commit),
		version.WithBuildDate(date),
		version.WithBuildBy(builder),
	)

	return &v
}
