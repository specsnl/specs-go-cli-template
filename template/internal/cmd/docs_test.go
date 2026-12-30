package cmd_test

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"[[ .GoModule ]]/internal/cmd"
)

const (
	repoRoot      = "../.."
	overviewPage  = "docs/[[ .ArchitectureDir ]]/overview.md"
	decisionsPage = "docs/[[ .ArchitectureDir ]]/decisions.md"
)

func TestDocs_Commands(t *testing.T) {
	commands, _ := surface(cmd.NewRootCmd())

	assertSameList(t, overviewPage, "Commands", commands)
}

func TestDocs_Flags(t *testing.T) {
	_, flags := surface(cmd.NewRootCmd())

	assertSameList(t, overviewPage, "Flags", flags)
}

func TestDocs_Dependencies(t *testing.T) {
	// An indirect dependency ends in a comment, so it doesn't match.
	direct := regexp.MustCompile(`(?m)^(?:require |\t)(\S+) v\S+$`)

	assertSameList(t, decisionsPage, "Dependencies", submatches(direct, readRepoFile(t, "go.mod")))
}

func TestDocs_PackageStructure(t *testing.T) {
	listed := treePaths(section(t, overviewPage, "Package structure"))

	for _, p := range listed {
		if _, err := os.Stat(filepath.Join(repoRoot, p)); err != nil {
			t.Errorf("%s lists %s, which doesn't exist", overviewPage, p)
		}
	}

	for _, p := range packages(t) {
		if !slices.Contains(listed, p) {
			t.Errorf("%s doesn't list the package %s", overviewPage, p)
		}
	}
}

// surface returns the commands of the tree that do something, and the flags
// each command defines, as a user types them. Hidden ones are left out.
func surface(c *cobra.Command) (commands, flags []string) {
	if c.Hidden {
		return nil, nil
	}

	if c.Runnable() {
		commands = append(commands, c.CommandPath())
	}

	// Read from the usage text: visiting the flags takes an import of pflag,
	// which would make it a direct dependency.
	name := regexp.MustCompile(`(?m)^ +(?:-\w, )?--([\w-]+)`)
	for _, flag := range submatches(name, c.NonInheritedFlags().FlagUsages()) {
		flags = append(flags, c.CommandPath()+" --"+flag)
	}

	for _, sub := range c.Commands() {
		subCommands, subFlags := surface(sub)
		commands = append(commands, subCommands...)
		flags = append(flags, subFlags...)
	}

	return commands, flags
}

// packages returns the directories under internal/ that hold Go code.
func packages(t *testing.T) []string {
	t.Helper()

	var dirs []string

	err := fs.WalkDir(os.DirFS(repoRoot), "internal", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() && d.Name() == "testdata" {
			return fs.SkipDir
		}

		if dir := path.Dir(p); path.Ext(p) == ".go" && !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return dirs
}

// treePaths returns the path of every entry in a tree drawn with ├── and └──,
// where each level is four characters wide.
func treePaths(tree string) []string {
	var parents, paths []string

	for line := range strings.Lines(tree) {
		indent, entry, ok := strings.Cut(line, "── ")
		if !ok {
			continue
		}

		name, _, _ := strings.Cut(strings.TrimSpace(entry), " ")
		depth := min(utf8.RuneCountInString(indent)/4, len(parents))
		parents = append(parents[:depth], name)
		paths = append(paths, path.Join(parents...))
	}

	return paths
}

// assertSameList fails for every name that is only in want, or only in the
// first column of the table under heading.
func assertSameList(t *testing.T, page, heading string, want []string) {
	t.Helper()

	if len(want) == 0 {
		t.Fatalf("found nothing in the code to compare with %q in %s", heading, page)
	}

	firstColumn := regexp.MustCompile("(?m)^\\| *`([^`]+)`")
	listed := submatches(firstColumn, section(t, page, heading))

	for _, name := range want {
		if !slices.Contains(listed, name) {
			t.Errorf("%s doesn't list `%s` under %q", page, name, heading)
		}
	}

	for _, name := range listed {
		if !slices.Contains(want, name) {
			t.Errorf("%s lists `%s` under %q, but the code doesn't have it", page, name, heading)
		}
	}
}

// section returns the text of page between "## heading" and the next one.
func section(t *testing.T, page, heading string) string {
	t.Helper()

	_, text, ok := strings.Cut(readRepoFile(t, page), "\n## "+heading+"\n")
	if !ok {
		t.Fatalf("%s has no section %q", page, heading)
	}

	text, _, _ = strings.Cut(text, "\n## ")

	return text
}

func submatches(re *regexp.Regexp, text string) []string {
	var found []string
	for _, match := range re.FindAllStringSubmatch(text, -1) {
		found = append(found, match[1])
	}

	return found
}

func readRepoFile(t *testing.T, name string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(repoRoot, name))
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}
