package html

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestBuilder_ZeroValue confirms that a Builder declared with var works like one from New.
func TestBuilder_ZeroValue(t *testing.T) {

	var b Builder
	b.Div().Class("wrapper")
	b.Span().InnerText("a<b")
	require.Equal(t, `<div class="wrapper"><span>a&lt;b</span></div>`, b.String())
}

// TestBuilder_ZeroValue_EveryMethod calls each method first on its own zero-value Builder.
func TestBuilder_ZeroValue_EveryMethod(t *testing.T) {

	tests := map[string]func(b *Builder) string{
		"String":      func(b *Builder) string { return b.String() },
		"Bytes":       func(b *Builder) string { return string(b.Bytes()) },
		"ReadString":  func(b *Builder) string { return b.ReadString() },
		"Close":       func(b *Builder) string { return b.Close().String() },
		"CloseAll":    func(b *Builder) string { return b.CloseAll().String() },
		"EndBracket":  func(b *Builder) string { return b.EndBracket().String() },
		"Reset":       func(b *Builder) string { b.Reset(); return b.String() },
		"Grow":        func(b *Builder) string { b.Grow(8); return b.String() },
		"Reader":      func(b *Builder) string { data, _ := io.ReadAll(b.Reader()); return string(data) },
		"SubTree":     func(b *Builder) string { b.SubTree(); return b.String() },
		"Len and Cap": func(b *Builder) string { require.Zero(t, b.Len()); require.Zero(t, b.Cap()); return "" },
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var b Builder
			require.NotPanics(t, func() {
				require.Empty(t, test(&b))
			})
		})
	}
}

// TestBuilder_ZeroValue_Space confirms that Space gives a zero-value Builder its buffer.
func TestBuilder_ZeroValue_Space(t *testing.T) {

	var b Builder
	b.Space()
	require.Equal(t, 1, b.Len())
	require.GreaterOrEqual(t, b.Cap(), 1)
	require.Equal(t, " ", b.String())
}

// TestBuilder_ZeroValue_SubTree confirms that a sub-tree shares a zero-value Builder's buffer.
func TestBuilder_ZeroValue_SubTree(t *testing.T) {

	var b Builder
	b.SubTree().Span().InnerText("x")
	require.Equal(t, `<span>x</span>`, b.String())
}

// TestBuilder_Nil confirms that every method of a nil *Builder is a no-op.
func TestBuilder_Nil(t *testing.T) {

	var b *Builder

	require.NotPanics(t, func() {
		b.Div().Class("x").InnerText("y")
		b.Input("text", "name").Value("v").Close()
		b.Space().Close().CloseAll().EndBracket()
		b.Reset()
		b.Grow(8)
	})

	require.Empty(t, b.String())
	require.Empty(t, b.Bytes())
	require.Empty(t, b.ReadString())
	require.Zero(t, b.Len())
	require.Zero(t, b.Cap())

	data, err := io.ReadAll(b.Reader())
	require.NoError(t, err)
	require.Empty(t, data)
}

// TestBuilder_Nil_SubTree confirms that the sub-tree of a nil *Builder is a working Builder.
func TestBuilder_Nil_SubTree(t *testing.T) {

	var b *Builder
	sub := b.SubTree()
	sub.Div().InnerText("x")
	require.Equal(t, `<div>x</div>`, sub.String())
}

// TestBuilder_Grow_Negative confirms that a negative size is ignored, where strings.Builder panics.
func TestBuilder_Grow_Negative(t *testing.T) {

	b := New()
	require.NotPanics(t, func() {
		b.Grow(-1)
		b.Grow(0)
	})
	require.Empty(t, b.String())
}

// TestElement_ZeroValue confirms that every method is a no-op on an Element no Builder created.
func TestElement_ZeroValue(t *testing.T) {

	var element Element

	require.NotPanics(t, func() {
		element.Start().Attr("a", "b").ForceAttr("c", "").Class("x").Value("v")
		element.InnerText("text").InnerHTML("<b>html</b>")
		element.EndBracket().Close()
	})
}

// TestElement_Nil confirms that every method is a no-op on a nil *Element.
func TestElement_Nil(t *testing.T) {

	var element *Element

	require.NotPanics(t, func() {
		element.Start().Attr("a", "b").ForceAttr("c", "").Aria("label", "x").HxGet("/x")
		element.InnerText("text").InnerHTML("<b>html</b>")
		element.EndBracket().Close()
	})
	require.Nil(t, element.Close())
}
