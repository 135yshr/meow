// Package docs holds the written documentation. The Go file here is a test
// only: it checks that the copies the website serves still say what the
// documents in this directory say.
package docs_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// pair names a document that exists twice: once here, and once on the website
// for Hugo to serve.
type pair struct {
	doc  string // path under docs, such as "spec.md"
	site string // path under website/content, such as "doc/spec.md"
}

// paired lists the documents that exist twice. The release notes are served
// as a blog page, the others under website/content/doc.
var paired = []pair{
	{"spec.md", "doc/spec.md"},
	{"reference.md", "doc/reference.md"},
	{"stdlib.md", "doc/stdlib.md"},
	{"internals.md", "doc/internals.md"},
	{"proving-with-lean.md", "doc/proving-with-lean.md"},
	{"guardrails.md", "doc/guardrails.md"},
	{"release-notes.md", "blog/release-notes.md"},
}

// TestTheWebsiteSaysWhatTheDocumentsSay checks each pair line by line.
//
// The two copies are kept by hand, and had drifted seventeen commits apart
// before this test existed — the website went on describing a language without
// scram, without a basket, and without any way to reach a Go package. Nothing
// says so when it happens: the site builds, the tests pass, and only a reader
// finds out.
//
// A copy differs from its document in exactly two ways, both deliberate. Hugo
// needs front matter where the document has its title, and the opening line is
// written for a search engine rather than for a reader who already arrived.
// Everything after that has to match.
func TestTheWebsiteSaysWhatTheDocumentsSay(t *testing.T) {
	for _, p := range paired {
		name := p.doc
		t.Run(name, func(t *testing.T) {
			doc := readLines(t, p.doc)
			site := readLines(t, filepath.Join("..", "website", "content", p.site))

			body, ok := afterFrontMatter(site)
			if !ok {
				t.Fatalf("website/content/%s has no front matter", p.site)
			}
			// The document opens with its title; the copy opens with its own
			// first line, which is the one difference allowed after this.
			want := trimBlank(dropTitle(doc))
			got := trimBlank(body)
			if len(want) == 0 || len(got) == 0 {
				t.Fatalf("one of the pair is empty: docs=%d website=%d", len(want), len(got))
			}
			want, got = want[1:], got[1:]

			for i := range max(len(want), len(got)) {
				switch {
				case i >= len(want):
					t.Fatalf("website/content/%s has a line docs/%s does not, at %d: %q\n"+
						"copy the document over the website's, keeping its front matter and opening line",
						p.site, name, i+2, got[i])
				case i >= len(got):
					t.Fatalf("docs/%s has a line the website copy does not, at %d: %q\n"+
						"copy the document over the website's, keeping its front matter and opening line",
						name, i+2, want[i])
				case want[i] != got[i]:
					t.Fatalf("docs/%s and its website copy differ at line %d:\n  docs:    %q\n  website: %q\n"+
						"copy the document over the website's, keeping its front matter and opening line",
						name, i+2, want[i], got[i])
				}
			}
		})
	}
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read %s: %v", path, err)
	}
	// A checkout on Windows may carry CRLF. Left alone, every line would keep
	// a trailing \r, the front matter's "---" would not be recognized, and the
	// test would report drift that is not there.
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	return strings.Split(strings.TrimRight(text, "\n"), "\n")
}

// afterFrontMatter drops Hugo's `---` block from the front of a copy.
func afterFrontMatter(lines []string) ([]string, bool) {
	if len(lines) == 0 || lines[0] != "---" {
		return nil, false
	}
	for i := 1; i < len(lines); i++ {
		if lines[i] == "---" {
			return lines[i+1:], true
		}
	}
	return nil, false
}

// dropTitle drops a document's `# ` heading, which the copy has as front matter.
func dropTitle(lines []string) []string {
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
		return lines[1:]
	}
	return lines
}

func trimBlank(lines []string) []string {
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	return lines
}

// relativeMarkdownLink matches `](spec.md)` and `](spec.md#anchor)`: a link
// written for GitHub, where it names a file next to the document.
var relativeMarkdownLink = regexp.MustCompile(`\]\(([^)\s#:/][^)\s#:]*\.md)(#[^)\s]*)?\)`)

// TestEveryRelativeLinkOfTheWebsiteNamesAPage checks that the links the website
// copies inherit from the documents lead somewhere. The site's render-link
// hook turns a link to `spec.md` into the page Hugo serves for it, and does
// nothing when the site has no such page: the link is left as written and
// opens a 404. A document linked to before it had a copy there, and this is
// how that is found.
func TestEveryRelativeLinkOfTheWebsiteNamesAPage(t *testing.T) {
	site := filepath.Join("..", "website", "content")
	files, err := filepath.Glob(filepath.Join(site, "doc", "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no website documents found (%v)", err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range relativeMarkdownLink.FindAllStringSubmatch(string(data), -1) {
			name := filepath.Base(m[1])
			found := false
			for _, section := range []string{"doc", "learn"} {
				if _, err := os.Stat(filepath.Join(site, section, name)); err == nil {
					found = true
				}
			}
			if !found {
				t.Errorf("%s links to %s, which is not a page of the website", filepath.Base(file), m[1])
			}
		}
	}
}
