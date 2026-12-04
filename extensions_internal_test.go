package asciidoctor

import (
	"strings"
	"testing"
)

// D8: registering a registered group again bound its handlers to new bridge
// handles without releasing the old ones.
func TestRegisterGroupAgainReleasesHandles(t *testing.T) {
	a, err := New(WithRuntimeDir(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	calls := 0
	g := a.Extensions().Group("again").Postprocessor(PostprocessorFunc(func(_ *Document, out string) (string, error) {
		calls++
		return out + "!", nil
	}), nil)
	if err := g.Register(); err != nil {
		t.Fatal(err)
	}
	before := a.b.HandleCount()
	if err := g.Register(); err != nil {
		t.Fatal(err)
	}
	if after := a.b.HandleCount(); after != before {
		t.Fatalf("handles after registering the group again: %d, want %d", after, before)
	}
	out, err := a.Convert("x", nil)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || !strings.HasSuffix(out, "!") || strings.HasSuffix(out, "!!") {
		t.Fatalf("processor ran %d times, output %q; want once", calls, out)
	}
}

// An inline node a macro processor returns with a "subs" attribute has the
// substitutions applied in the node's own context: an inline macro in the
// text sees the node as its parent, not the node the processor was called
// with. The substituted text itself converts the same either way; this is
// what a context-sensitive macro in the text can tell.
func TestInlineMacroSubsRunInTheNodesOwnContext(t *testing.T) {
	a, err := New(WithRuntimeDir(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	g := a.Extensions().Group("context")
	// wrap:<name>[] returns a phrase node carrying its name and applying
	// the normal substitutions to text that asks for the context.
	g.InlineMacro("wrap", InlineMacroProcessorFunc(
		func(parent Node, target string, attrs map[string]any) (*PhraseNode, error) {
			n, err := CreatePhraseNode(parent, "quoted", "ctx:see[]", Attributes{"subs": "normal"}, nil)
			if err != nil {
				return nil, err
			}
			n.SetAttr("who", target, true)
			return n, nil
		}), nil)
	// ctx:<any>[] answers its parent's context and who attribute.
	g.InlineMacro("ctx", InlineMacroProcessorFunc(
		func(parent Node, target string, attrs map[string]any) (*PhraseNode, error) {
			who, _ := parent.Attr("who").(string)
			return CreatePhraseNode(parent, "quoted", parent.Context()+":"+who, nil, nil)
		}), nil)
	if err := g.Register(); err != nil {
		t.Fatal(err)
	}
	out, err := a.Convert("before wrap:name[]. after", nil)
	if err != nil {
		t.Fatal(err)
	}
	// The parent is the wrap node: its context is quoted and it carries
	// the name. With the enclosing paragraph as the parent, the answer
	// would be "paragraph:".
	if want := "quoted:name"; !strings.Contains(out, want) {
		t.Fatalf("output %q does not contain %q", out, want)
	}
}
