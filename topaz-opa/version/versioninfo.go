package version

import (
	_ "embed"

	"github.com/aserto-dev/topaz/internal/version"
	"github.com/open-policy-agent/opa/v1/ast"
	version2 "github.com/open-policy-agent/opa/v1/version"
)

const (
	name string = "topaz-opa"
	desc string = "Topaz OPA"
	url  string = "https://topaz-authz.com"
)

//go:embed topaz-opa.txt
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
		version.WithProperty("OPA version", version2.Version),
		version.WithProperty("Rego version", ast.DefaultRegoVersion.String()),
	)

	return &v
}
