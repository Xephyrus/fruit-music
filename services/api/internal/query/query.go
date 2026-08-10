package query

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Q map[string]any

func (q Q) String(key string, def ...string) string {
	if v, ok := q[key]; ok && v != nil {
		switch t := v.(type) {
		case string:
			return t
		case []string:
			if len(t) > 0 {
				return t[0]
			}
		case float64:
			return strconv.FormatFloat(t, 'f', -1, 64)
		case int:
			return strconv.Itoa(t)
		case json.Number:
			return t.String()
		case bool:
			if t {
				return "true"
			}
			return "false"
		default:
			return fmt.Sprint(t)
		}
	}
	if len(def) > 0 {
		return def[0]
	}
	return ""
}

func (q Q) Int(key string, def int) int {
	s := q.String(key)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func (q Q) Bool(key string, def bool) bool {
	v, ok := q[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		if t == "" {
			return def
		}
		return t == "true" || t == "1"
	default:
		return def
	}
}

func (q Q) CookieMap() map[string]string {
	c, ok := q["cookie"]
	if !ok || c == nil {
		return map[string]string{}
	}
	switch t := c.(type) {
	case map[string]string:
		return t
	case map[string]any:
		out := map[string]string{}
		for k, v := range t {
			out[k] = fmt.Sprint(v)
		}
		return out
	case string:
		return CookieToJSON(t)
	default:
		return map[string]string{}
	}
}

func CookieToJSON(cookie string) map[string]string {
	out := map[string]string{}
	if cookie == "" {
		return out
	}
	for _, item := range strings.Split(cookie, ";") {
		arr := strings.SplitN(item, "=", 2)
		if len(arr) != 2 {
			continue
		}
		out[strings.TrimSpace(arr[0])] = strings.TrimSpace(arr[1])
	}
	return out
}

func CookieObjToString(cookie map[string]string) string {
	parts := make([]string, 0, len(cookie))
	for k, v := range cookie {
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
	}
	return strings.Join(parts, "; ")
}
