package html_test

import (
	"fmt"

	"github.com/benpate/html"
)

// A document is written from top to bottom. Opening an element finishes the one before
// it, and String closes every tag that is still open.
func Example() {

	b := html.New()

	b.Div().Class("wrapper")
	b.Div().Class("inner")
	b.Form("post", "/my-server")
	b.Input("text", "FullName").Value("John Connor")
	b.Input("text", "Email").Value("john@connor.mil")

	fmt.Println(b.String())

	// Output: <div class="wrapper"><div class="inner"><form method="post" action="/my-server"><input type="text" name="FullName" value="John Connor"><input type="text" name="Email" value="john@connor.mil"></form></div></div>
}

// The zero value of a Builder is ready to use.
func ExampleBuilder() {

	var b html.Builder

	b.H1().InnerText("Hello")

	fmt.Println(b.String())

	// Output: <h1>Hello</h1>
}

// Close ends a container, so that the next element becomes its sibling and not its child.
func ExampleBuilder_Close() {

	b := html.New()

	b.Table()
	b.TR()
	b.TD().InnerText("one")
	b.TD().InnerText("two")
	b.Close() // ends the first row
	b.TR()
	b.TD().InnerText("three")

	fmt.Println(b.String())

	// Output: <table><tr><td>one</td><td>two</td></tr><tr><td>three</td></tr></table>
}

// SubTree lets a function write a fragment, and close all of its own tags, without closing
// the tags its caller still has open.
func ExampleBuilder_SubTree() {

	writeOptions := func(b *html.Builder) {
		b.Option("Red", "r")
		b.OptionSelected("Green", "g")
		b.CloseAll()
	}

	b := html.New()

	b.Label("color").InnerText("Color")
	b.Select("color").ID("color")
	writeOptions(b.SubTree())
	b.Close()
	b.Button().Type("submit").InnerText("Save")

	fmt.Println(b.String())

	// Output: <label for="color">Color</label><select name="color" id="color"><option value="r">Red</option><option value="g" selected="true">Green</option></select><button type="submit">Save</button>
}

// ReadString returns what has been written so far and leaves the open tags open, so a
// page can be sent in pieces.
func ExampleBuilder_ReadString() {

	b := html.New()

	b.HTML()
	b.Head()
	b.Title("My Page")
	b.Close()
	b.Body().EndBracket() // ReadString does not finish a tag that is still being written

	fmt.Println(b.ReadString())

	b.Div().InnerText("content")

	fmt.Println(b.String())

	// Output:
	// <html><head><title>My Page</title></head><body>
	// <div>content</div></body></html>
}

// Attribute values are escaped, so a value may come from user input.
func ExampleElement_Attr() {

	b := html.New()

	b.A(`/search?q="cats"&page=2`).Attr("title", `Say "hello"`).InnerText("Search")

	fmt.Println(b.String())

	// Output: <a href="/search?q=&#34;cats&#34;&amp;page=2" title="Say &#34;hello&#34;">Search</a>
}

// InnerText escapes its content. InnerHTML writes it as given, so it takes trusted markup only.
func ExampleElement_InnerText() {

	b := html.New()

	b.Div().InnerText("<script>alert(1)</script>")
	b.Div().InnerHTML("<b>trusted</b>")

	fmt.Println(b.String())

	// Output: <div>&lt;script&gt;alert(1)&lt;/script&gt;</div><div><b>trusted</b></div>
}
