package main

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed studio/*.luau
var studioFiles embed.FS

func place(key string) []byte {
	var out strings.Builder
	out.WriteString(`<roblox version="4" xmlns:xmime="http://www.w3.org/2005/05/xmlmime" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><External>null</External><External>nil</External>`)
	add := func(class, name, file string) {
		src, err := studioFiles.ReadFile("studio/" + file + ".luau")
		if err != nil {
			panic(err)
		}
		text := strings.ReplaceAll(strings.ReplaceAll(string(src), "__LOCAL_KEY__", key), "]]>", "]]]]><![CDATA[>")
		fmt.Fprintf(&out, `<Item class="%s" referent="RBX%s"><Properties><string name="Name">%s</string><ProtectedString name="Source"><![CDATA[%s]]></ProtectedString></Properties></Item>`, class, name, name, text)
	}
	out.WriteString(`<Item class="Workspace" referent="RBX0"><Properties><bool name="StreamingEnabled">false</bool></Properties></Item><Item class="HttpService" referent="RBX1"><Properties><bool name="HttpEnabled">true</bool></Properties></Item><Item class="ServerScriptService" referent="RBX2">`)
	add("ModuleScript", "RouteCore", "RouteCore")
	add("ModuleScript", "RouteMap", "Map")
	add("Script", "RouteServer", "Server")
	out.WriteString(`</Item><Item class="StarterPlayer" referent="RBX3"><Item class="StarterPlayerScripts" referent="RBX4">`)
	add("LocalScript", "RouteClient", "Client")
	out.WriteString("</Item></Item></roblox>")
	return []byte(out.String())
}
