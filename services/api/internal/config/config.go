package config

import (
	"encoding/json"
	"os"
	"strconv"
	"sync"
)

type AppConf struct {
	APIDomain        string `json:"apiDomain"`
	EapiDomain       string `json:"eapiDomain"`
	XeapiDomain      string `json:"xeapiDomain"`
	Domain           string `json:"domain"`
	ClDomain         string `json:"clDomian"`
	ClDomain3        string `json:"clDomian3"`
	DunDomainV3      string `json:"dunDomainV3"`
	DunStaticDomain  string `json:"dunStaticDomain"`
	Encrypt          bool   `json:"encrypt"`
	EncryptResponse  bool   `json:"encryptResponse"`
	ClientSign       string `json:"clientSign"`
	CheckToken       string `json:"checkToken"`
}

type FileConfig struct {
	ResourceTypeMap map[string]string `json:"resourceTypeMap"`
	APP_CONF        AppConf           `json:"APP_CONF"`
}

type Env struct {
	Port                 string
	Host                 string
	CORSAllowOrigin      string
	NeteaseCookie        string
	EnableGeneralUnblock bool
	EnableProxy          bool
	ProxyURL             string
	EnableFLAC           bool
	SelectMaxBR          bool
	FollowSourceOrder    bool
	EnableRandomCNIP     bool
}

var (
	mu       sync.RWMutex
	fileCfg  FileConfig
	envCfg   Env
	loaded   bool
)

func DefaultAppConf() AppConf {
	return AppConf{
		APIDomain:       "https://interface.music.163.com",
		EapiDomain:      "https://interfacepc.music.163.com",
		XeapiDomain:     "https://interface3.music.163.com",
		Domain:          "https://music.163.com",
		Encrypt:         true,
		EncryptResponse: false,
	}
}

func Load(configJSONPath string) error {
	cfg := FileConfig{APP_CONF: DefaultAppConf()}
	if configJSONPath != "" {
		b, err := os.ReadFile(configJSONPath)
		if err == nil {
			_ = json.Unmarshal(b, &cfg)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	fileCfg = cfg
	envCfg = Env{
		Port:                 getenv("PORT", "3080"),
		Host:                 getenv("HOST", "127.0.0.1"),
		CORSAllowOrigin:      getenv("CORS_ALLOW_ORIGIN", "*"),
		NeteaseCookie:        os.Getenv("NETEASE_COOKIE"),
		EnableGeneralUnblock: envBool("ENABLE_GENERAL_UNBLOCK", false),
		EnableProxy:          envBool("ENABLE_PROXY", false),
		ProxyURL:             os.Getenv("PROXY_URL"),
		EnableFLAC:           envBool("ENABLE_FLAC", false),
		SelectMaxBR:          envBool("SELECT_MAX_BR", false),
		FollowSourceOrder:    envBool("FOLLOW_SOURCE_ORDER", false),
		EnableRandomCNIP:     envBool("ENABLE_RANDOM_CN_IP", false),
	}
	loaded = true
	return nil
}

func App() AppConf {
	mu.RLock()
	defer mu.RUnlock()
	if !loaded {
		return DefaultAppConf()
	}
	return fileCfg.APP_CONF
}

func GetEnv() Env {
	mu.RLock()
	defer mu.RUnlock()
	return envCfg
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
