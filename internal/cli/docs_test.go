// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryPagesDocumentEveryCommand(t *testing.T) {
	t.Parallel()

	root := newRootCommand(&app{out: &bytes.Buffer{}, errOut: &bytes.Buffer{}}, "test")
	dir := t.TempDir()
	// A page left by a group that no longer exists has to go.
	if err := os.WriteFile(filepath.Join(dir, "cli-gone.md"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The hand-written landing page has to stay.
	if err := os.WriteFile(filepath.Join(dir, "cli.md"), []byte("landing"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeRegistryPages(root, dir); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, "cli-gone.md")); !os.IsNotExist(err) {
		t.Errorf("cli-gone.md survived: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "cli.md")); err != nil {
		t.Errorf("cli.md was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "cli-completion.md")); !os.IsNotExist(err) {
		t.Errorf("completion has a page: %v", err)
	}

	for _, group := range registryGroups(root) {
		page, err := os.ReadFile(filepath.Join(dir, "cli-"+group.Name()+".md"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(page)
		if !strings.Contains(text, `subcategory: "apple CLI"`) {
			t.Errorf("%s: no subcategory", group.Name())
		}
		for _, cmd := range runnable(group) {
			if !strings.Contains(text, "\n## "+cmd.CommandPath()+"\n") {
				t.Errorf("%s: no section for %q", group.Name(), cmd.CommandPath())
			}
		}
		// Outside code, a bare < would be read as HTML and dropped.
		inCode := false
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "```") {
				inCode = !inCode
				continue
			}
			if !inCode && strings.Contains(line, "<") {
				t.Errorf("%s: unescaped < in %q", group.Name(), line)
			}
		}
	}

	release, err := os.ReadFile(filepath.Join(dir, "cli-release.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(release)
	if strings.Index(text, "## apple release submit") > strings.Index(text, "## apple release phased") {
		t.Error("release phased comes before release submit")
	}
	if !strings.Contains(text, "| `--bundle-id` | `APPLE_BUNDLE_ID` |  | the app's bundle ID |") {
		t.Error("the --bundle-id row does not name its variable in its own column")
	}
}

func TestSplitEnvironment(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ usage, text, env string }{
		{"the app's bundle ID (env APPLE_BUNDLE_ID)", "the app's bundle ID", "APPLE_BUNDLE_ID"},
		{"IOS or MAC_OS (default) (env APPLE_PLATFORM)", "IOS or MAC_OS (default)", "APPLE_PLATFORM"},
		{"help for apple", "help for apple", ""},
	} {
		text, env := splitEnvironment(tc.usage)
		if text != tc.text || env != tc.env {
			t.Errorf("splitEnvironment(%q) = %q, %q; want %q, %q", tc.usage, text, env, tc.text, tc.env)
		}
	}
}
