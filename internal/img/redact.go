// Copyright © 2020 The Homeport Team
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package img

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// SetRedactColor sets the fill and outline of every redaction box.
func (s *Scaffold) SetRedactColor(value string) error {
	switch strings.ToLower(value) {
	case "red":
		value = "#FF0000"
	case "black":
		value = "#000000"
	}

	c, err := ParseHexColor(value)
	if err != nil || c.A != 255 {
		return fmt.Errorf("invalid redaction color %q, use red, black or an opaque #RRGGBB color", value)
	}
	s.redactColor = c
	return nil
}

// Redact marks literal matches and flag values in the command and output for image
// rendering. Call after adding content and before limiting rows, so a match
// cut by the row limit still covers its visible prefix.
func (s *Scaffold) Redact(values, flags []string) {
	if len(values) == 0 && len(flags) == 0 {
		return
	}

	// Layout source offsets count runes, independent of ANSI styling and wrapping.
	text := make([]rune, len(s.content))
	for i, r := range s.content {
		text[i] = r.Symbol
	}

	s.redacted = make([]bool, len(text))
	if len(flags) > 0 {
		s.redactFlagValues(text, flags)
	}
	for _, value := range values {
		if value == "" {
			continue
		}
		pattern := []rune(value)
		// Advance one rune even after a match to include overlapping occurrences.
		for i := 0; i+len(pattern) <= len(text); i++ {
			if slices.Equal(text[i:i+len(pattern)], pattern) {
				s.cover(i, i+len(pattern))
			}
		}
	}
}

func (s *Scaffold) cover(start, end int) {
	for i := start; i < end; i++ {
		s.redacted[i] = true
	}
}

// Scan logical lines before wrapping. Delay covering whitespace between
// words until we know the next word belongs to the same value.
func (s *Scaffold) redactFlagValues(text []rune, flags []string) {
	coverFrom := -1
	for i := 0; i < len(text); {
		if unicode.IsSpace(text[i]) {
			if text[i] == '\n' {
				coverFrom = -1
			}
			i++
			continue
		}

		end := wordEnd(text, i)
		word := text[i:end]
		if argEnd := s.groupedArgEnds[i]; argEnd > end {
			// A single argv value such as "first --second" is indivisible.
			if coverFrom >= 0 || slices.Contains(word, '=') {
				end = argEnd
				word = text[i:end]
			}
		}
		name := word
		if eq := slices.Index(word, '='); eq >= 0 {
			name = word[:eq]
		}
		if isFlag(name) {
			coverFrom = -1
			if slices.Contains(flags, string(name)) {
				coverFrom = i + len(name)
				if len(name) < len(word) {
					coverFrom++ // Keep the '=' visible.
				}
				for coverFrom < len(text) && unicode.IsSpace(text[coverFrom]) {
					coverFrom++
				}
			}
		}

		if coverFrom >= 0 && coverFrom < end {
			s.cover(coverFrom, end)
			coverFrom = end
		}
		i = end
	}
}

func isFlag(word []rune) bool {
	if len(word) < 2 || word[0] != '-' {
		return false
	}
	if strings.ContainsAny(string(word), " \t") {
		return false
	}
	// A negative number can be a value. A standalone "--" ends a value.
	return word[1] == '-' || unicode.IsLetter(word[1]) || word[1] == '_'
}

// Quoted and escaped spaces can precede flag-like text inside a value.
func wordEnd(text []rune, start int) int {
	var quote rune
	i := start
	for ; i < len(text) && text[i] != '\n'; i++ {
		c := text[i]
		switch {
		case c == '\\' && quote != '\'':
			if i+1 < len(text) && text[i+1] != '\n' {
				i++
			}
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			if i == start || text[i-1] == '=' {
				quote = c
			}
		case unicode.IsSpace(c):
			return i
		}
	}
	return i
}

// A match touching any part of a grapheme hides the whole displayed character.
func (s *Scaffold) isRedacted(segment layoutSegment) bool {
	end := min(segment.SourceEnd, len(s.redacted))
	return segment.SourceStart < end && slices.Contains(s.redacted[segment.SourceStart:end], true)
}
