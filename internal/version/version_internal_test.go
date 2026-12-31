// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

package version

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestOverride(t *testing.T) {
	t.Parallel()

	info := get("v9.9.9")
	if info.Version != "v9.9.9" {
		t.Errorf("version = %q", info.Version)
	}

	if text := long(info); !strings.HasPrefix(text, "goreca v9.9.9\n") || !strings.Contains(text, "go:") {
		t.Errorf("unexpected long description:\n%s", text)
	}
}

func TestLongDetails(t *testing.T) {
	t.Parallel()

	text := long(Info{Version: "v1", Revision: "abc", Modified: true, Time: "today", GoVersion: "go1", Platform: "a/b"})

	for _, want := range []string{"revision: abc (modified)", "built:    today", "go:       go1 a/b"} {
		if !strings.Contains(text, want) {
			t.Errorf("long description lacks %q:\n%s", want, text)
		}
	}
}

func TestGet(t *testing.T) {
	t.Parallel()

	info := Get()

	if info.Version == "" || info.GoVersion == "" || !strings.Contains(info.Platform, "/") {
		t.Errorf("incomplete build information %+v", info)
	}

	if String() != info.Version || !strings.HasPrefix(Long(), "goreca "+info.Version+"\n") {
		t.Error("String or Long differ from Get")
	}
}

func TestModuleVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		build debug.BuildInfo
		want  string
	}{
		{debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v1.0.0"}}, "v1.0.0"},
		{debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app", Version: "v9.0.0"},
			Deps: []*debug.Module{{Path: "example.com/x", Version: "v1"}, {Path: modulePath, Version: "v0.1.0"}},
		}, "v0.1.0"},
		{debug.BuildInfo{Main: debug.Module{Path: "example.com/app"}}, "(devel)"},
	}

	for _, tt := range tests {
		if got := moduleVersion(&tt.build); got != tt.want {
			t.Errorf("moduleVersion = %q, want %q", got, tt.want)
		}
	}

	if Module() == "" {
		t.Error("Module() is empty")
	}
}
