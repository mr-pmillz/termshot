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
	"image/color"
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	t.Parallel()

	// Each # represents one covered terminal cell, each . a visible one.
	tests := []struct {
		name    string
		input   string
		values  []string
		flags   []string
		columns int
		maxRows int
		want    []string
	}{
		{
			name:   "literal substrings and repeated phrases",
			input:  "a.b axb A.B a.b\none two,three!",
			values: []string{"a.b", "two,three"},
			want:   []string{"###.........###", "....#########."},
		},
		{
			name:   "overlapping matches",
			input:  "<abababc>",
			values: []string{"aba", "abc"},
			want:   []string{".#######."},
		},
		{
			name:    "color changes and line wrapping",
			input:   "id=se\x1b[34mcr\x1b[0met!",
			values:  []string{"secret"},
			columns: 6,
			want:    []string{"...###", "###."},
		},
		{
			name:   "whole graphemes and expanded tabs",
			input:  "é=👍🏽\te\u0301!",
			values: []string{"👍", "\t", "\u0301"},
			want:   []string{"..#####."},
		},
		{
			name:    "match crosses the truncation boundary",
			input:   "name=secret\nextra",
			values:  []string{"secret"},
			columns: 8,
			maxRows: 2,
			want:    []string{".....###", "..."},
		},
		{
			name:   "unmatched and empty values",
			input:  "visible",
			values: []string{"", "absent"},
			want:   []string{"......."},
		},
		{
			name:  "multiple words up to another flag and end of line",
			input: "cmd --key a b --log ok -p two words\npublic",
			flags: []string{"--key", "-p"},
			want:  []string{"..........###.............#########", "......"},
		},
		{
			name:  "exact flag names and repeated assignments",
			input: "-pp x -p=a -p --key-file v --key=bc -p xyz",
			flags: []string{"-p", "--key"},
			want:  []string{".........#.......................##....###"},
		},
		{
			name:  "quoted flag-like text and a negative number",
			input: "--key 'a --b c' -v\n-p=-12 -- -q",
			flags: []string{"--key", "-p"},
			want:  []string{"......#########...", "...###......"},
		},
		{
			name:    "styled flag and wrapped value combined with a literal",
			input:   "x --k\x1b[34mey=abcdef\x1b[0m -v",
			flags:   []string{"--key"},
			values:  []string{"x"},
			columns: 10,
			want:    []string{"#.......##", "####..."},
		},
		{
			name:  "escaped spaces tabs and empty values",
			input: "-p\ta\\ --b -x\n-p\n-p= --ok",
			flags: []string{"-p"},
			want:  []string{"....######...", "..", "........"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := NewImageCreator()
			s.SetMargin(0)
			s.SetPadding(0)
			s.DrawShadow(false)
			s.DrawDecorations(false)
			s.SetColumns(tt.columns)
			if err := s.AddContent(strings.NewReader(tt.input)); err != nil {
				t.Fatal(err)
			}
			s.Redact(tt.values, tt.flags)
			s.LimitRenderedRows(tt.maxRows)
			got, err := s.Image()
			if err != nil {
				t.Fatal(err)
			}

			w, h := s.cellSize()
			if got.Bounds().Dy() != len(tt.want)*int(h) {
				t.Fatalf("unexpected image height %d", got.Bounds().Dy())
			}
			for row, mask := range tt.want {
				y := row*int(h) + int(h)/2
				for x := range len(mask) * int(w) {
					pixel := color.RGBAModel.Convert(got.At(x, y))
					covered := pixel == (color.RGBA{R: 255, A: 255})
					if covered != (mask[x/int(w)] == '#') {
						t.Fatalf(
							"unexpected pixel at (%d, %d) in row %q, got %v",
							x, y, mask, pixel,
						)
					}
				}
			}
		})
	}
}

func TestSetRedactColor(t *testing.T) {
	t.Parallel()

	s := NewImageCreator()
	for _, invalid := range []string{"bogus", "#ffffff00", "#1234567f", "#GGHHII"} {
		if err := s.SetRedactColor(invalid); err == nil {
			t.Errorf("accepted invalid or translucent color %q", invalid)
		}
	}
}
