package main

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
)

//go:embed ui/*
var ui embed.FS

func page() string {
	read := func(name string) string {
		b, e := ui.ReadFile("ui/" + name)
		if e != nil {
			panic(e)
		}
		return string(b)
	}
	data := func(file, mime string) string {
		return "data:image/" + mime + ";base64," + base64.StdEncoding.EncodeToString([]byte(read(file)))
	}
	css := strings.ReplaceAll(read("style.css"), "roles.webp", data("roles.webp", "webp"))
	return strings.NewReplacer(
		`<link rel="stylesheet" href="style.css">`, "<style>"+css+"</style>",
		"icon.svg", data("icon.svg", "svg+xml"),
		`<script src="engine.js"></script>`, "<script>"+read("engine.js")+"</script>",
		`<script src="hub.js"></script>`, "<script>"+read("hub.js")+"</script>",
		`<script src="live.js"></script>`, "<script>"+read("live.js")+"</script>",
		`<script src="route.js"></script>`, "<script>"+read("route.js")+"</script>",
		`<script src="app.js"></script>`, "<script>"+read("app.js")+"</script>",
	).Replace(read("index.html"))
}

func writeSettings(path, data string) error {
	if len(data) > 262144 || !json.Valid([]byte(data)) {
		return errors.New("invalid settings")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(data), 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func keyCode(s string) (uintptr, uintptr) {
	parts := strings.Split(s, "+")
	mod := uintptr(0x4000) // MOD_NOREPEAT
	for _, m := range parts[:len(parts)-1] {
		switch m {
		case "Ctrl":
			mod |= 2
		case "Shift":
			mod |= 4
		case "Alt":
			mod |= 1
		default:
			return 0, 0
		}
	}
	k := parts[len(parts)-1]
	if len(k) == 1 && (k[0] >= 'A' && k[0] <= 'Z' || k[0] >= '0' && k[0] <= '9') {
		return mod, uintptr(k[0])
	}
	if strings.HasPrefix(k, "F") {
		if n, e := strconv.Atoi(k[1:]); e == nil && n >= 1 && n <= 11 {
			return mod, uintptr(111 + n)
		}
	}
	return mod, map[string]uintptr{"Home": 36, "End": 35, "Pause": 19, "Insert": 45}[k]
}
