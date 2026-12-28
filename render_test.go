package main

import (
	"bytes"
	"testing"
)

func TestRenderSVGIsDeterministic(t *testing.T) {
	words := scores{"go": 5, "docker": 3, "podman": 3}

	first := renderSVG(words, themes[0])
	second := renderSVG(words, themes[0])

	if !bytes.Equal(first, second) {
		t.Error("same input produced different SVG")
	}
}
