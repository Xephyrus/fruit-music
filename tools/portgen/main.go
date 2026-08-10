package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	src := flag.String("src", defaultSrc(), "path to api-enhanced/module")
	out := flag.String("out", defaultOut(), "output directory for generated Go handlers")
	flag.Parse()

	entries, err := os.ReadDir(*src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "portgen: read src %q: %v\n", *src, err)
		os.Exit(1)
	}

	var modules []*parsedModule
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".js") {
			continue
		}
		path := filepath.Join(*src, e.Name())
		body, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "portgen: read %q: %v\n", path, err)
			os.Exit(1)
		}
		if strings.TrimSpace(string(body)) == "" {
			continue
		}
		pm := parseModule(e.Name(), string(body))
		if pm == nil {
			continue
		}
		// Prefer snake_case name matching JS basename (route registry Name field).
		pm.Name = strings.TrimSuffix(e.Name(), ".js")
		modules = append(modules, pm)
	}

	if err := generateAll(*out, modules); err != nil {
		fmt.Fprintf(os.Stderr, "portgen: generate: %v\n", err)
		os.Exit(1)
	}
}

func defaultSrc() string {
	candidates := []string{
		filepath.FromSlash("../api-enhanced/module"),
		filepath.FromSlash("../../api-enhanced/module"),
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return filepath.FromSlash("../../api-enhanced/module")
}

func defaultOut() string {
	candidates := []string{
		filepath.FromSlash("services/api/internal/module"),
		filepath.FromSlash("../../services/api/internal/module"),
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return filepath.FromSlash("services/api/internal/module")
}
