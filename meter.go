package main

import (
	"regexp"
	"strconv"
	"strings"
)

type metrics struct{ FPS, Ping, RTT string }

// OCR can lose the decimal point or read a trailing 9 as g.
// Only repair a single fractional digit directly before a rate or RTT unit.
var splitRate = regexp.MustCompile(`(?i)(\brender[^a-z0-9]{0,32}[0-9]{1,3})[ \t]+([0-9])(\s*/\s*s\b)`)
var trailingNine = regexp.MustCompile(`(?i)([0-9]{1,4}[.,])\s*g(\s*m\s*s\s*of\s*RTT\b)`)
var decimalSpaces = regexp.MustCompile(`([0-9])\s*([.,])\s*([0-9])`)
var renderRate = regexp.MustCompile(`(?i)\brender[^a-z0-9]{0,32}([0-9]{1,3}(?:[.,][0-9]+)?)\s*(?:[/|]\s*[s5]\b|fps\b)`)
var fpsLabel = regexp.MustCompile(`(?i)\bfps\s*[:=]?\s*([0-9]{1,3}(?:[.,][0-9]+)?)\b`)
var dataPing = regexp.MustCompile(`(?i)\bping[^a-z0-9]{0,16}([0-9]{1,4}(?:[.,][0-9]+)?)\s*m\s*(?:sec|s)\b`)
var physicsRTT = regexp.MustCompile(`(?i)\b([0-9]{1,4}(?:[.,][0-9]+)?)\s*m\s*(?:sec|s)\s*of\s*RTT\b`)

func parseMeter(s string) metrics {
	s = splitRate.ReplaceAllString(s, "${1}.${2}${3}")
	s = trailingNine.ReplaceAllString(s, "${1}9${2}")
	s = decimalSpaces.ReplaceAllString(s, "${1}${2}${3}")
	read := func(r *regexp.Regexp) string {
		m := r.FindStringSubmatch(s)
		if len(m) < 2 {
			return ""
		}
		v, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	fps := read(renderRate)
	if fps == "" {
		fps = read(fpsLabel)
	}
	return metrics{fps, read(dataPing), read(physicsRTT)}
}
