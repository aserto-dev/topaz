package cmd

type CLI struct {
	Version VersionCmd `cmd:"" help:"version info"`
}

type VersionCmd struct {
	Json  bool `flag:"json" help:"output version info as JSON object"`
	NoArt bool `flag:"no-art" help:"suppress ASCII art output"`
}
