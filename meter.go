package main

import (
	"regexp"
	"strconv"
	"strings"
)

type metrics struct{ FPS, Ping, RTT string }

var renderRate = regexp.MustCompile(`(?i)\brender[^a-z0-9\n]{0,24}([0-9]{1,3}(?:[.,][0-9]+)?)\s*/\s*s\b`)
var dataPing = regexp.MustCompile(`(?i)\bping[^a-z0-9]{0,16}([0-9]{1,4}(?:[.,][0-9]+)?)\s*m(?:sec|s)\b`)
var physicsRTT = regexp.MustCompile(`(?i)\b([0-9]{1,4}(?:[.,][0-9]+)?)\s*m(?:sec|s)\s*of\s*RTT\b`)

func parseMeter(s string) metrics {
	read := func(r *regexp.Regexp) string {
		m := r.FindStringSubmatch(s)
		if len(m) < 2 {
			return ""
		}
		v, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", "."), 64)
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return metrics{read(renderRate), read(dataPing), read(physicsRTT)}
}
