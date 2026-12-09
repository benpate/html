package html

import (
	"io"
	"strings"
)

// Builder collects tags and attributes into a strings.Builder efficiently.
// A zero value works, except that the embedded Write methods need New or an earlier call.
type Builder struct {
	*strings.Builder
	last *Element
}

// New generates a fully initialized Builder
func New() *Builder {
	var builder strings.Builder
	return &Builder{
		Builder: &builder,
	}
}

// Empty creates a new "empty" or non-container element that WILL NOT have an end tag
func (builder *Builder) Empty(name string) *Element {
	return builder.Element(name, false)
}

// Container creates a new "container" element that WILL have an end tag.
func (builder *Builder) Container(name string) *Element {
	return builder.Element(name, true)
}

// Element adds a new HTML element to the builder
func (builder *Builder) Element(name string, container bool) *Element {

	result := &Element{
		builder:   builder,
		name:      name,
		container: container,
	}

	// RULE: A nil Builder has no buffer, so its Elements write nothing.
	if builder == nil {
		return result
	}

	builder.allocate()

	// If there's already another element on the stack then
	// we probably have some cleanup to do for it first.
	if builder.last != nil {

		// If the last element is NOT a container, then it should
		// be closed and popped from the stack.
		if !builder.last.container {
			builder.Close()
		} else {
			// If it IS a container, then it should at least
			// get an EndBracket
			builder.last.EndBracket()
		}

		// Point the result at the rest of the stack
		result.parent = builder.last
	}

	// Save this current element on the stack.
	builder.last = result

	return result.Start()
}

// Space adds a single space character to the buffer
func (builder *Builder) Space() *Builder {

	// RULE: A nil Builder has no buffer to write to.
	if builder == nil {
		return builder
	}

	builder.Grow(1)
	builder.WriteString(" ") // #nosec G104 -- strings.Builder's Write methods always return a nil error
	return builder
}

// SubTree generates a new Builder that shares this Builder's string buffer.
// This is useful when sending a Builder to another function, so that the
// other function can maintain its own stack of elements -- and potentially
// call .CloseAll() -- without affecting this current builder.
func (builder *Builder) SubTree() *Builder {

	// RULE: A nil Builder has no buffer to share, so the sub-tree gets its own.
	if builder == nil {
		return New()
	}

	builder.allocate()

	// If we're beginning a sub-tree, then guarantee that the most recent tag has at
	// least been ended properly.
	builder.EndBracket()

	return &Builder{
		Builder: builder.Builder,
	}
}

// EndBracket adds an end bracket to the last tag on the stack
func (builder *Builder) EndBracket() *Builder {

	// RULE: A nil Builder, or an empty stack, has no tag to end.
	if builder == nil || builder.last == nil {
		return builder
	}

	// Write the closing HTML to the buffer
	builder.last.EndBracket()

	return builder
}

// ReadString reads the existing contents of the buffer but DOES NOT
// close any existing tags.  This is useful for reading the header
// of an HTML document before calling a subroutine that will fill in
// its body.
func (builder *Builder) ReadString() string {

	// RULE: A nil Builder has nothing to read.
	if builder == nil {
		return ""
	}

	builder.allocate()

	// Read the raw buffer via the embedded strings.Builder. The overridden
	// Builder.String would call CloseAll, which closes open tags and empties the
	// element stack -- the opposite of this method's contract.
	result := builder.Builder.String()

	// Capture the buffer's capacity before Reset clears it, so the freed space can
	// be reused for the content written after this read.
	capacity := builder.Cap()
	builder.Reset()
	builder.Grow(capacity)

	return result
}

// Reader returns the string as an io.Reader.
func (builder *Builder) Reader() io.Reader {
	return strings.NewReader(builder.String())
}

// String returns the assembled HTML as a string.  It overrides
// the default behavior of the strings.Builder by also calling
// CloseAll() on all unclosed tags in the stack before generating HTML.
func (builder *Builder) String() string {

	// RULE: A nil Builder holds no HTML.
	if builder == nil {
		return ""
	}

	builder.allocate()

	builder.CloseAll()
	return builder.Builder.String()
}

// Bytes returns the assembled HTML as a slice of bytes.
func (builder *Builder) Bytes() []byte {
	return []byte(builder.String())
}

// CloseAll calls .Close() until the stack is empty.
func (builder *Builder) CloseAll() *Builder {

	// RULE: A nil Builder has no stack to close.
	if builder == nil {
		return builder
	}

	for builder.last != nil {
		builder.Close()
	}

	// Everybody out of the pool
	return builder
}

// Close completes the last tag on the stack, then pops it off of the stack
func (builder *Builder) Close() *Builder {

	// RULE: A nil Builder, or an empty stack, has no tag to close.
	if builder == nil || builder.last == nil {
		return builder
	}

	// Write the closing HTML to the buffer
	builder.last.Close()

	return builder
}

// Grow reserves space for at least size more bytes. A size of zero or less is ignored.
func (builder *Builder) Grow(size int) {

	// RULE: strings.Builder.Grow panics on a negative size.
	if size <= 0 || builder == nil {
		return
	}

	builder.allocate()

	builder.Builder.Grow(size)
}

// Len returns the number of bytes written to the buffer so far.
func (builder *Builder) Len() int {

	if builder == nil {
		return 0
	}

	builder.allocate()

	return builder.Builder.Len()
}

// Cap returns the capacity of the buffer, in bytes.
func (builder *Builder) Cap() int {

	if builder == nil {
		return 0
	}

	builder.allocate()

	return builder.Builder.Cap()
}

// Reset empties the buffer. It DOES NOT clear the stack of open elements.
func (builder *Builder) Reset() {

	if builder == nil {
		return
	}

	builder.allocate()

	builder.Builder.Reset()
}

// allocate gives a zero-value Builder its buffer. The receiver must not be nil.
func (builder *Builder) allocate() {
	if builder.Builder == nil {
		builder.Builder = new(strings.Builder)
	}
}
