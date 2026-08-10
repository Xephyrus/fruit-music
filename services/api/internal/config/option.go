package config

import "os"

// Option mirrors Node createOption(query, crypto, checkToken).
type Option struct {
	Crypto     string
	Cookie     any
	UA         string
	Proxy      string
	RealIP     string
	RandomCNIP bool
	ER         *bool
	Domain     string
	CheckToken any
	Headers    map[string]string
	TimeoutMS  int
	IP         string
	// xeapi session (filled by client)
	SessionID  string
	SessionKey string
}

func CreateOption(q map[string]any, crypto string, checkToken any) Option {
	opt := Option{
		Crypto:     firstString(q["crypto"], crypto),
		Cookie:     firstAny(q["cookie"], GetEnv().NeteaseCookie),
		UA:         asString(q["ua"]),
		Proxy:      asString(q["proxy"]),
		RealIP:     asString(q["realIP"]),
		Domain:     asString(q["domain"]),
		CheckToken: firstAny(q["checkToken"], checkToken),
		TimeoutMS:  asInt(q["timeout"]),
	}
	if h, ok := q["headers"].(map[string]string); ok {
		opt.Headers = h
	} else if h, ok := q["headers"].(map[string]any); ok {
		opt.Headers = map[string]string{}
		for k, v := range h {
			opt.Headers[k] = asString(v)
		}
	}
	env := GetEnv()
	if env.EnableRandomCNIP {
		opt.RandomCNIP = !isFalse(q["randomCNIP"])
	} else {
		opt.RandomCNIP = isTrue(q["randomCNIP"])
	}
	if v, ok := q["e_r"]; ok {
		b := toBool(v)
		opt.ER = &b
	}
	_ = os.Getenv // keep import if unused later
	return opt
}

func firstString(a any, b string) string {
	if s := asString(a); s != "" {
		return s
	}
	return b
}

func firstAny(a, b any) any {
	if a == nil || a == "" {
		return b
	}
	return a
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	default:
		return ""
	}
}

func asInt(v any) int {
	switch t := v.(type) {
	case int:
		return t
	case float64:
		return int(t)
	case string:
		n, _ := strconvAtoi(t)
		return n
	default:
		return 0
	}
}

func strconvAtoi(s string) (int, error) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, nil
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}

func isTrue(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1"
	default:
		return false
	}
}

func isFalse(v any) bool {
	switch t := v.(type) {
	case bool:
		return !t
	case string:
		return t == "false" || t == "0"
	default:
		return false
	}
}

func toBool(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1"
	default:
		return false
	}
}
