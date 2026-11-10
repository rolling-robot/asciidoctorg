package apitest

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/rolling-robot/asciidoctorg"
)

// xhtmlSource has the nodes whose html5 output differs between the HTML and
// the XML syntax: void elements and boolean attributes.
const xhtmlSource = `:icons:

Line one +
line two.

image::a.png[A]

An image:b.png[B] inline.

'''

[cols="1,1"]
|===
|a |b
|===

NOTE: A note.

video::clip.mp4[opts=autoplay]
`

// delegating registers a Go converter for backend "confluence" that hands
// every node to the builtin converter for builtin, and returns the output of
// xhtmlSource through it.
func delegating(t *testing.T, builtin string) string {
	t.Helper()
	a := newInstance(t)
	b, err := a.BuiltinConverter(builtin)
	check(t, err)
	conv := asciidoctor.ConverterFunc(func(node asciidoctor.Node, transform string, opts map[string]any) (string, error) {
		return b.Convert(node, transform, opts)
	})
	check(t, a.RegisterConverter(conv, &asciidoctor.BackendTraits{Basebackend: "html", HTMLSyntax: "xml"}, "confluence"))
	return mustConvert(t, a, xhtmlSource, &asciidoctor.Options{Backend: "confluence"})
}

// Delegating to "xhtml5" gives what Asciidoctor's own xhtml5 backend writes.
func TestBuiltinConverterXHTML5MatchesBackend(t *testing.T) {
	got := delegating(t, "xhtml5")
	want := mustConvert(t, instance(t), xhtmlSource, &asciidoctor.Options{Backend: "xhtml5"})
	eq(t, "xhtml5 delegation", got, want)
}

func TestBuiltinConverterXHTML5WellFormed(t *testing.T) {
	out := delegating(t, "xhtml5")
	mustContain(t, out, "<br/>", `<img src="a.png" alt="A"/>`, "<hr/>", `autoplay="autoplay"`)
	d := xml.NewDecoder(strings.NewReader("<root>" + out + "</root>"))
	for {
		if _, err := d.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			t.Fatalf("not well-formed XML: %v\n%s", err, out)
		}
	}
}

func TestBuiltinConverterHTML5StaysHTML(t *testing.T) {
	out := delegating(t, "html5")
	mustContain(t, out, "<br>", `<img src="a.png" alt="A">`, "<hr>")
	mustNotContain(t, out, "<br/>", "<hr/>")
}

func TestBuiltinConverterBackendNames(t *testing.T) {
	eq(t, "xhtml", delegating(t, "xhtml"), delegating(t, "xhtml5"))
	eq(t, "html", delegating(t, "html"), delegating(t, "html5"))
	a := instance(t)
	for _, name := range []string{"docbook", "docbook5", "manpage"} {
		if _, err := a.BuiltinConverter(name); err != nil {
			t.Errorf("BuiltinConverter(%q): %v", name, err)
		}
	}
	for _, name := range []string{"xdocbook5", "pdf", "xhtml4", ""} {
		if _, err := a.BuiltinConverter(name); err == nil {
			t.Errorf("BuiltinConverter(%q): expected an error", name)
		}
	}
}
