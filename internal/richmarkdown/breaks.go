// SPDX-License-Identifier: Apache-2.0
package richmarkdown

import (
	"regexp"
	"strings"
)

// BlockLine matches a heading, table row or bullet: a line that proves a text
// was written as Markdown. Numbered lines prove nothing, because people and
// rich pastes write "1. Title" in plain text too.
var BlockLine = regexp.MustCompile(`(?m)^[ \t]{0,3}(#{1,6}[ \t]|\||[-*+][ \t])`)

var (
	// tableRule is the delimiter row of a table written without outer pipes.
	tableRule = regexp.MustCompile(`(?m)^[ \t:-]*-[ \t:-]*\|[ \t|:-]*$`)
	// layoutTag is HTML that lays out its own lines, where a newline is only
	// whitespace in the source. The classic Bot API tags (b, i, a, code, pre,
	// blockquote and the like) are not here: with them a newline is a break.
	layoutTag = regexp.MustCompile(`(?i)<(?:p|br|div|h[1-6]|ul|ol|li|table|thead|tbody|tr|td|th|hr|img|video|audio|center|section|article|header|footer|main|nav|aside|figure|details|summary|html|body|tg-(?:map|collage|slideshow|document|math-block|button-row))[\s/>]`)

	anyTag       = regexp.MustCompile(`^</?[a-zA-Z][^<>]*>`)
	quoteOpens   = regexp.MustCompile(`(?i)^</?blockquote(?:\s[^<>]*)?>`)
	quoteEnds    = regexp.MustCompile(`(?i)</?blockquote(?:\s[^<>]*)?>$`)
	quotePrefix  = regexp.MustCompile(`^ {0,3}> ?`)
	numberedLine = regexp.MustCompile(`^ {0,3}(\d{1,9})[.)](?:[ \t]|$)`)
	ruleLine     = regexp.MustCompile(`^(?:-+|=+|\*{3,}|_{3,})$`)
	definition   = regexp.MustCompile(`^\[[^\]]+\]:`)
)

// KeepLineBreaks turns the single newlines of a text that is not Markdown into
// <br>. Rich Markdown reads a newline inside a paragraph as a space, so a plain
// text, or HTML written for the classic parse_mode, would arrive as one glued
// paragraph.
//
// Any heading, table or bullet line outside code marks the source as Markdown,
// where a newline may be only the width of somebody's editor, and any layout
// tag marks it as HTML that breaks its own lines; both are returned unchanged.
// Newlines that already separate blocks stay as they are: blank lines, code,
// display formulas, quotes, numbered items and rules.
func KeepLineBreaks(source string) string {
	if !strings.Contains(source, "\n") {
		return source
	}
	mask := maskLiterals(source)
	if BlockLine.MatchString(mask) || tableRule.MatchString(mask) || layoutTag.MatchString(mask) {
		return source
	}
	var out strings.Builder
	out.Grow(len(source) + 64)
	var previous textLine
	offset := 0
	for i, raw := range strings.Split(mask, "\n") {
		line := newTextLine(raw, i == 0, previous)
		content := source[offset+line.prefix : offset+len(raw)]
		switch {
		case i == 0:
			out.WriteString(source[:len(raw)])
		case !line.blank && !previous.blank && previous.quoted && !line.quoted:
			// Markdown would continue the quote onto this line.
			out.WriteString("\n\n" + content)
		case continues(previous, line):
			out.WriteString("<br>" + strings.TrimLeft(content, " \t"))
		default:
			out.WriteString("\n" + source[offset:offset+len(raw)])
		}
		offset += len(raw) + 1
		previous = line
	}
	return out.String()
}

// textLine is one masked line and what it means to its neighbours.
type textLine struct {
	text   string // without the quote marker and surrounding whitespace
	prefix int    // length of the quote marker
	quoted, blank,
	code, // indented code block
	inList, // a numbered list is open
	item bool // starts a numbered item
}

func newTextLine(raw string, first bool, previous textLine) textLine {
	var line textLine
	line.prefix = len(quotePrefix.FindString(raw))
	line.quoted = line.prefix > 0
	content := raw[line.prefix:]
	line.text = strings.TrimSpace(content)
	line.blank = line.text == ""
	if line.blank {
		return line
	}
	fresh := first || previous.blank || previous.quoted != line.quoted
	indented := strings.HasPrefix(content, "    ") || strings.HasPrefix(content, "\t")
	line.code = indented && (fresh || previous.code)
	// Inside a paragraph only "1." opens a list; "2." needs one already open.
	number := numberedLine.FindStringSubmatch(content)
	line.inList = !fresh && previous.inList
	line.item = number != nil && (fresh || line.inList || number[1] == "1")
	line.inList = line.inList || line.item
	return line
}

// continues reports whether Markdown would glue line to previous with a space.
func continues(previous, line textLine) bool {
	switch {
	case previous.blank || line.blank || previous.quoted != line.quoted:
		return false
	case previous.code || line.code || line.item:
		return false
	case ruleLine.MatchString(previous.text) || ruleLine.MatchString(line.text):
		return false
	case definition.MatchString(previous.text) || definition.MatchString(line.text):
		return false
	case strings.HasSuffix(previous.text, `\`): // Already a Markdown hard break.
		return false
	case previous.text[len(previous.text)-1] == maskedBlock || line.text[0] == maskedBlock:
		return false
	}
	return !quoteEnds.MatchString(previous.text) && !quoteOpens.MatchString(line.text)
}

const (
	maskedInline = '\x00'
	maskedBlock  = '\x01'
)

// maskLiterals returns source with every literal byte replaced, newlines
// included, so what is left are the lines Markdown would read as text. The
// result has the length of source. Code blocks, <pre> and $$...$$ become
// maskedBlock; code spans and <code>, maskedInline. A tag keeps its text and
// loses its newlines.
func maskLiterals(source string) string {
	mask := []byte(source)
	fill := func(start, end int, with byte) {
		for i := start; i < end; i++ {
			mask[i] = with
		}
	}
	fence, fenceStart, proseStart, offset := "", 0, 0, 0
	for _, line := range strings.SplitAfter(source, "\n") {
		content := strings.TrimSuffix(line, "\n")
		marker := len(quotePrefix.FindString(content))
		content = content[marker:]
		end := offset + len(strings.TrimSuffix(line, "\n"))
		if fence != "" {
			if closesFence(content, fence) {
				fill(fenceStart, end, maskedBlock)
				fence, proseStart = "", end
			}
		} else if opened := openingFence(content); opened != "" {
			maskProse(source, proseStart, offset, fill)
			fence, fenceStart = opened, offset+marker // Still a quoted line.
		}
		offset += len(line)
	}
	if fence != "" { // An unclosed fence runs to the end.
		fill(fenceStart, len(source), maskedBlock)
	} else {
		maskProse(source, proseStart, len(source), fill)
	}
	return string(mask)
}

func maskProse(source string, start, end int, fill func(start, end int, with byte)) {
	text := source[start:end]
	for i := 0; i < len(text); {
		next, with := i+1, byte(0)
		switch {
		case text[i] == '\\' && i+1 < len(text) && text[i+1] != '\n':
			i += 2
			continue
		case text[i] == '`':
			run := backtickRun(text, i)
			next, with = i+run, maskedInline
			// A code span does not cross a blank line.
			if closed := codeSpanEnd(text, i); !strings.Contains(text[i:closed], "\n\n") {
				next = closed
			}
		case strings.HasPrefix(text[i:], "$$"):
			next, with = i+2, maskedInline
			if closed := strings.Index(text[i+2:], "$$"); closed >= 0 && !strings.Contains(text[i+2:i+2+closed], "\n\n") {
				next, with = i+2+closed+2, maskedBlock
			}
		case text[i] == '<':
			if closed := literalElementEnd(text, i); closed > i+1 {
				next, with = closed, maskedInline
				if strings.EqualFold(text[i:i+4], "<pre") {
					with = maskedBlock
				}
				break
			}
			tag := anyTag.FindString(text[i:])
			for j := range len(tag) {
				if tag[j] == '\n' {
					fill(start+i+j, start+i+j+1, maskedInline)
				}
			}
			i += max(len(tag), 1)
			continue
		default:
			i++
			continue
		}
		fill(start+i, start+next, with)
		i = next
	}
}
