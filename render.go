package main

import (
	"bytes"
	"fmt"
	"html"
	"math"
	"slices"
	"strings"
)

const (
	width, height    = 800, 330
	minFont, maxFont = 16, 56
	charWidth        = 0.6 // glyph width of a monospace font, in em
	padding          = 8
	gap              = 6
	stretch          = 1.8 // widens the spiral to match the canvas
)

type theme struct {
	file, background string
	palette          []string
}

// Backgrounds match the README activity graph.
var themes = []theme{
	{"wordcloud-dark.svg", "#282828", []string{"#fabd2f", "#8ec07c", "#fe8019"}},
	{"wordcloud-light.svg", "#ffffff", []string{"#b57614", "#427b58", "#af3a03"}},
}

type box struct{ x, y, w, h float64 }

func (a box) overlaps(b box) bool {
	return a.x < b.x+b.w+gap && b.x < a.x+a.w+gap &&
		a.y < b.y+b.h+gap && b.y < a.y+a.h+gap
}

// place walks an Archimedean spiral (r = kθ) until the box fits.
func place(w, h float64, taken []box) (box, bool) {
	for t := 0.0; t < 120*math.Pi; t += 0.1 {
		r := 2 * t
		b := box{width/2 + r*math.Cos(t)*stretch - w/2, height/2 + r*math.Sin(t) - h/2, w, h}
		inside := b.x >= 0 && b.y >= 0 && b.x+w <= width && b.y+h <= height
		if inside && !slices.ContainsFunc(taken, b.overlaps) {
			return b, true
		}
	}
	return box{}, false
}

// renderSVG draws the words from the highest score down. The output is deterministic.
func renderSVG(words scores, t theme) []byte {
	order := make([]string, 0, len(words))
	highest, lowest := 0, math.MaxInt
	for word, score := range words {
		order = append(order, word)
		highest, lowest = max(highest, score), min(lowest, score)
	}
	slices.SortFunc(order, func(a, b string) int {
		if words[a] != words[b] {
			return words[b] - words[a]
		}
		return strings.Compare(a, b)
	})

	var svg bytes.Buffer
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" font-family="monospace">`+"\n", width, height, width, height)
	fmt.Fprintf(&svg, `<rect width="100%%" height="100%%" rx="8" fill="%s"/>`+"\n", t.background)

	var taken []box
	for i, word := range order {
		ratio := float64(words[word]-lowest) / float64(max(highest-lowest, 1))
		size := minFont + ratio*(maxFont-minFont)
		textWidth := float64(len([]rune(word))) * size * charWidth
		b, ok := place(textWidth+2*padding, size+2*padding, taken)
		if !ok {
			continue
		}
		taken = append(taken, b)
		color := t.palette[i%len(t.palette)]
		fmt.Fprintf(&svg, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="%s" fill-opacity="0.12" stroke="%s" stroke-opacity="0.3"/>`+"\n",
			b.x, b.y, b.w, b.h, color, color)
		fmt.Fprintf(&svg, `<text x="%.1f" y="%.1f" font-size="%.1f" textLength="%.1f" lengthAdjust="spacingAndGlyphs" text-anchor="middle" dominant-baseline="central" fill="%s">%s</text>`+"\n",
			b.x+b.w/2, b.y+b.h/2, size, textWidth, color, html.EscapeString(word))
	}
	svg.WriteString("</svg>\n")
	return svg.Bytes()
}
