package version

import (
	_ "embed"
)

const (
	name string = "topaz"
	desc string = "Cloud Native Authorization"
	url  string = "https://topaz-authz.com"
)

//go:embed art.txt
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

func GetVersionInfo() *Info {
	vi := getVersionInfo(
		WithName(name),
		WithDesc(desc),
		WithURL(url),
		WithAsciiArt(asciiArt),
		WithVersion(ver),
		WithCommit(commit),
		WithBuildDate(date),
		WithBuildBy(builder),
	)

	return &vi
}
