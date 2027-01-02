/*
Copyright 2022 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package version

import (
	"cmp"
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
	"text/tabwriter"
	"time"
)

const unknown = "unknown"

// Info provides the version info.
type Info struct {
	Name       string            `json:"name"`
	Desc       string            `json:"desc"`
	URL        string            `json:"url"`
	Version    string            `json:"version"`
	Commit     string            `json:"commit"`
	BuildDate  string            `json:"build_date"`
	GoVersion  string            `json:"go_version"`
	Compiler   string            `json:"compiler"`
	Platform   string            `json:"platform"`
	Builder    string            `json:"builder"`
	AsciiArt   string            `json:"-"`
	Properties map[string]string `json:"-"`
}

func (i *Info) AddProperty(name, value string) {
	if i.Properties == nil {
		i.Properties = make(map[string]string)
	}

	i.Properties[name] = value
}

func getBuildInfo() *debug.BuildInfo {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}

	return bi
}

func getGitVersion(bi *debug.BuildInfo) string {
	if bi == nil {
		return ""
	}

	// TODO: remove this when the issue https://github.com/golang/go/issues/29228 is fixed.
	if bi.Main.Version == "(devel)" || bi.Main.Version == "" {
		return ""
	}

	return bi.Main.Version
}

func getCommit(bi *debug.BuildInfo) string {
	return getKey(bi, "vcs.revision")
}

func getBuildDate(bi *debug.BuildInfo) string {
	buildTime := getKey(bi, "vcs.time")

	t, err := time.Parse("2006-01-02T15:04:05Z", buildTime)
	if err != nil {
		return ""
	}

	return t.Format("2006-01-02T15:04:05")
}

func getKey(bi *debug.BuildInfo, key string) string {
	if bi == nil {
		return ""
	}

	for _, iter := range bi.Settings {
		if iter.Key == key {
			return iter.Value
		}
	}

	return ""
}

// Option can be used to customize the version after its gathered from the
// environment.
type Option func(i *Info)

func WithName(name string) Option {
	return func(i *Info) {
		i.Name = name
	}
}

func WithDesc(desc string) Option {
	return func(i *Info) {
		i.Desc = desc
	}
}

func WithURL(url string) Option {
	return func(i *Info) {
		i.URL = url
	}
}

func WithAsciiArt(name string) Option {
	return func(i *Info) {
		i.AsciiArt = name
	}
}

func WithVersion(ver string) Option {
	return func(i *Info) {
		if ver != "" {
			i.Version = ver
		}
	}
}

func WithCommit(commit string) Option {
	return func(i *Info) {
		if commit != "" {
			i.Commit = commit
		}
	}
}

func WithBuildDate(date string) Option {
	return func(i *Info) {
		if date != "" {
			i.BuildDate = date
		}
	}
}

func WithBuildBy(builder string) Option {
	return func(i *Info) {
		i.Builder = cmp.Or(builder, unknown)
	}
}

func WithProperty(name, value string) Option {
	return func(i *Info) {
		if i.Properties == nil {
			i.Properties = make(map[string]string)
		}

		i.Properties[name] = value
	}
}

// GetVersionInfo represents known information on how this binary was built.
func GetVersionInfo(options ...Option) Info {
	buildInfo := getBuildInfo()
	i := Info{
		Version:   cmp.Or(getGitVersion(buildInfo), "devel"),
		Commit:    cmp.Or(getCommit(buildInfo), unknown),
		BuildDate: cmp.Or(getBuildDate(buildInfo), unknown),
		GoVersion: runtime.Version(),
		Compiler:  runtime.Compiler,
		Platform:  fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
	}

	for _, opt := range options {
		opt(&i)
	}

	return i
}

// String returns the string representation of the version info.
func (i *Info) String() string {
	b := strings.Builder{}
	w := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)

	// name and description are optional.
	if i.Name != "" {
		if i.AsciiArt != "" {
			_, _ = fmt.Fprint(w, i.AsciiArt)
		}

		_, _ = fmt.Fprint(w, i.Name)

		if i.Desc != "" {
			_, _ = fmt.Fprintf(w, ": %s", i.Desc)
		}

		if i.URL != "" {
			_, _ = fmt.Fprintf(w, "\n%s", i.URL)
		}

		_, _ = fmt.Fprint(w, "\n\n")
	}

	_, _ = fmt.Fprintf(w, "Version:\t%s\n", i.Version)
	_, _ = fmt.Fprintf(w, "Commit:\t%s\n", i.Commit)
	_, _ = fmt.Fprintf(w, "BuildDate:\t%s\n", i.BuildDate)
	_, _ = fmt.Fprintf(w, "GoVersion:\t%s\n", i.GoVersion)
	_, _ = fmt.Fprintf(w, "Compiler:\t%s\n", i.Compiler)
	_, _ = fmt.Fprintf(w, "Platform:\t%s\n", i.Platform)
	_, _ = fmt.Fprintf(w, "Builder:\t%s\n", i.Builder)

	for k, v := range i.Properties {
		_, _ = fmt.Fprintf(w, "%s:\t%s\n", k, v)
	}

	_ = w.Flush()

	return b.String()
}

// JSONString returns the JSON representation of the version info.
func (i *Info) JSONString() (string, error) {
	b, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return "", err
	}

	return string(b), nil
}
