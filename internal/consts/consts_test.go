package consts

import (
	"strings"
	"testing"
)

func TestVersionFromTag(t *testing.T) {
	for _, tt := range []struct {
		name string
		tag  string
		want string
	}{
		{name: "development", tag: "", want: "dev"},
		{name: "prefixed tag", tag: "v1.2.3", want: "1.2.3"},
		{name: "unprefixed tag", tag: "1.2.3", want: "1.2.3"},
		{name: "prerelease tag", tag: "v1.2.3-rc.1", want: "1.2.3-rc.1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := versionFromTag(tt.tag); got != tt.want {
				t.Errorf("versionFromTag(%q) = %q, want %q", tt.tag, got, tt.want)
			}
		})
	}
}

func TestVersionMetadata(t *testing.T) {
	if want := versionFromTag(GitTag); Version != want {
		t.Errorf("Version = %q, want %q", Version, want)
	}
	if !strings.HasPrefix(Description, "Version: "+Version+"\n") {
		t.Errorf("Description does not contain Version: %q", Description)
	}
	if !strings.Contains(Description, "\nGit Tag: "+GitTag+"\n") {
		t.Errorf("Description does not contain GitTag: %q", Description)
	}
}
