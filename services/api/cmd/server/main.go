package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"fruit-music/services/api/internal/bootstrap"
	"fruit-music/services/api/internal/config"
	"fruit-music/services/api/internal/module"
	"fruit-music/services/api/internal/netease"
	"fruit-music/services/api/internal/server"
	"fruit-music/services/api/internal/util"
)

func main() {
	config.LoadDotEnv(".env", filepath.Join("..", "..", "..", ".env"), filepath.Join("..", "..", ".env"))

	cfgPath := findConfigJSON()
	if err := config.Load(cfgPath); err != nil {
		log.Printf("config load: %v", err)
	}

	cli := netease.NewClient()
	cli.DeviceID = util.DeviceID()
	cli.LoadAnonymousToken()
	cli.LoadXeapiPublicKey()

	fmt.Println("Bootstrapping anonymous token & xeapi key...")
	if err := bootstrap.Run(cli); err != nil {
		log.Printf("bootstrap: %v", err)
	}

	defs := module.All()
	srv := server.New(cli, defs)

	env := config.GetEnv()
	addr := net.JoinHostPort(env.Host, env.Port)
	fmt.Printf("\n  Fruit Music API (Go)\n  routes: %d\n  listen: http://%s\n\n", len(defs), displayAddr(addr))

	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}

func displayAddr(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "localhost" + addr
	}
	return addr
}

func findConfigJSON() string {
	candidates := []string{
		"internal/config/config.json",
		"services/api/internal/config/config.json",
		filepath.Join(filepath.Dir(os.Args[0]), "config.json"),
	}
	wd, _ := os.Getwd()
	candidates = append(candidates, filepath.Join(wd, "internal", "config", "config.json"))
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return candidates[0]
}
