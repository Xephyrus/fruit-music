package main

import "strings"

var specificRoutes = map[string]string{
	"daily_signin.js": "/daily_signin",
	"fm_trash.js":     "/fm_trash",
	"personal_fm.js":  "/personal_fm",
}

func routeForFile(name string) string {
	if r, ok := specificRoutes[name]; ok {
		return r
	}
	base := strings.TrimSuffix(name, ".js")
	return "/" + strings.ReplaceAll(base, "_", "/")
}
