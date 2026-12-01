package consts

import (
	"runtime"
	"strings"
)

const ProjName = "md2img"

var (
	// GitTag is injected at build time with -ldflags -X.
	GitTag      = ""
	GitCommit   = ""
	BuildTime   = ""
	Version     = versionFromTag(GitTag)
	Description = "Version: " + Version +
		"\nGo Version: " + runtime.Version() +
		"\nGit Tag: " + GitTag +
		"\nGit Commit: " + GitCommit +
		"\nBuild Time: " + BuildTime
)

func versionFromTag(tag string) string {
	if tag == "" {
		return "dev"
	}
	return strings.TrimPrefix(tag, "v")
}
