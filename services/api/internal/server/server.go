package server

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fruit-music/services/api/internal/config"
	"fruit-music/services/api/internal/module"
	"fruit-music/services/api/internal/netease"
	"fruit-music/services/api/internal/query"
	"fruit-music/services/api/internal/unblock"
)

//go:embed assets/favicon.png
var staticAssets embed.FS

type Server struct {
	Mux    *http.ServeMux
	Client *netease.Client
	cache  *memoryCache
	routes int
	startedAt time.Time
}

func New(cli *netease.Client, defs []module.Def) *Server {
	s := &Server{
		Mux:       http.NewServeMux(),
		Client:    cli,
		cache:     newMemoryCache(),
		routes:    len(defs),
		startedAt: time.Now().UTC(),
	}
	s.mount(defs)
	return s
}

func (s *Server) Handler() http.Handler {
	return s.corsMiddleware(s.cacheMiddleware(s.Mux))
}

func (s *Server) mount(defs []module.Def) {
	s.Mux.HandleFunc("/favicon.ico", serveFavicon)
	s.Mux.HandleFunc("/health", s.serveHealth)
	s.Mux.HandleFunc("/healthz", s.serveHealth)

	s.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, 200, map[string]any{
			"code":    200,
			"message": "Fruit Music API (Go port of api-enhanced)",
			"routes":  len(defs),
		})
	})

	for _, def := range defs {
		d := def
		s.Mux.HandleFunc(d.Route, func(w http.ResponseWriter, r *http.Request) {
			s.handleModule(w, r, d)
		})
	}
}

func (s *Server) serveHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	body := map[string]any{
		"status":  "ok",
		"service": "fruit-music-api",
		"uptime":  time.Since(s.startedAt).Round(time.Second).String(),
		"routes":  s.routes,
	}
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		return
	}
	writeJSON(w, http.StatusOK, body)
}

func serveFavicon(w http.ResponseWriter, r *http.Request) {
	// Small PNG served at classic favicon path (modern browsers accept it).
	serveAsset(w, r, "assets/favicon.png", "image/png")
}

func serveAsset(w http.ResponseWriter, r *http.Request, name, contentType string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	b, err := fs.ReadFile(staticAssets, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(b)
}

func (s *Server) handleModule(w http.ResponseWriter, r *http.Request, def module.Def) {
	q := parseRequestQuery(r)
	ip := ClientIP(r, s.Client.CNIP)
	if q.Bool("randomCNIP", false) || (config.GetEnv().EnableRandomCNIP && !isFalsey(q["randomCNIP"])) {
		ip = s.Client.CNIP
	}
	q["_ip"] = ip

	res, err := def.Handle(q, s.Client)
	if res == nil {
		msg := "Not Found"
		status := 404
		if err != nil {
			msg = err.Error()
			status = 502
		}
		writeJSON(w, status, map[string]any{"code": status, "data": nil, "msg": msg})
		return
	}

	if def.Route == "/song/url/v1" && config.GetEnv().EnableGeneralUnblock {
		_ = unblock.ApplyGeneral(q, s.Client, res)
	}

	writeModuleCookies(w, r, q, res)
	if err != nil {
		if code, ok := res.Body["code"]; ok && fmt.Sprint(code) == "301" {
			res.Body["msg"] = "需要登录"
		}
	}
	writeJSON(w, res.Status, res.Body)
}

func parseRequestQuery(r *http.Request) query.Q {
	q := query.Q{}
	q["cookie"] = collectCookies(r)

	for k, vals := range r.URL.Query() {
		if len(vals) == 1 {
			q[k] = vals[0]
		} else {
			q[k] = vals
		}
	}

	mergeRequestBody(r, q)

	if cs, ok := q["cookie"].(string); ok {
		q["cookie"] = query.CookieToJSON(cs)
	}
	return q
}

func collectCookies(r *http.Request) map[string]string {
	cookieMap := map[string]string{}
	for _, c := range r.Cookies() {
		cookieMap[c.Name] = c.Value
	}
	if raw := r.Header.Get("Cookie"); raw != "" {
		for _, pair := range splitCookies(raw) {
			if i := strings.IndexByte(pair, '='); i > 0 {
				k, err1 := url.QueryUnescape(strings.TrimSpace(pair[:i]))
				v, err2 := url.QueryUnescape(strings.TrimSpace(pair[i+1:]))
				if err1 == nil && err2 == nil {
					cookieMap[k] = v
				}
			}
		}
	}
	return cookieMap
}

func mergeRequestBody(r *http.Request, q query.Q) {
	ct := r.Header.Get("Content-Type")
	switch {
	case strings.Contains(ct, "application/json"):
		var body map[string]any
		b, _ := io.ReadAll(io.LimitReader(r.Body, 500<<20))
		if len(b) > 0 {
			_ = json.Unmarshal(b, &body)
			for k, v := range body {
				q[k] = v
			}
		}
	case strings.Contains(ct, "multipart/form-data"):
		_ = r.ParseMultipartForm(500 << 20)
		if r.MultipartForm != nil {
			for k, vals := range r.MultipartForm.Value {
				if len(vals) == 1 {
					q[k] = vals[0]
				} else {
					q[k] = vals
				}
			}
			for k, files := range r.MultipartForm.File {
				if len(files) > 0 {
					q[k] = files
				}
			}
		}
	default:
		_ = r.ParseForm()
		for k, vals := range r.PostForm {
			if len(vals) == 1 {
				q[k] = vals[0]
			} else {
				q[k] = vals
			}
		}
	}
}

func writeModuleCookies(w http.ResponseWriter, r *http.Request, q query.Q, res *netease.Result) {
	noCookie := false
	switch v := q["noCookie"].(type) {
	case bool:
		noCookie = v
	case string:
		noCookie = v == "true" || v == "1"
	}
	if noCookie || len(res.Cookie) == 0 {
		return
	}
	https := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
	for _, c := range res.Cookie {
		if https {
			c = c + "; SameSite=None; Secure"
		}
		w.Header().Add("Set-Cookie", c)
	}
}

func splitCookies(raw string) []string {
	parts := strings.Split(raw, ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	allowOrigins := parseCors(config.GetEnv().CORSAllowOrigin)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.Contains(r.URL.Path, ".") {
			origin := r.Header.Get("Origin")
			allow := pickCors(allowOrigins, origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "X-Requested-With,Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "PUT,POST,GET,DELETE,OPTIONS")
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			if allow != "" {
				w.Header().Set("Access-Control-Allow-Origin", allow)
				if allow != "*" {
					w.Header().Set("Vary", "Origin")
				}
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func parseCors(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func pickCors(allow []string, origin string) string {
	if allow == nil {
		if origin != "" {
			return origin
		}
		return "*"
	}
	for _, a := range allow {
		if a == "*" {
			return "*"
		}
		if origin != "" && a == origin {
			return origin
		}
	}
	return ""
}

func (s *Server) cacheMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			next.ServeHTTP(w, r)
			return
		}
		// Skip binary/static assets and health probes
		if strings.Contains(r.URL.Path, ".") || r.URL.Path == "/health" || r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}

		policy := cachePolicyFor(r.URL.Path)
		if policy.ttl <= 0 {
			w.Header().Set("X-Cache", "BYPASS")
			next.ServeHTTP(w, r)
			return
		}

		key := cacheKey(r, policy.includeCookie)
		if b, ok := s.cache.Get(key); ok {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("X-Cache", "HIT")
			w.Header().Set("X-Cache-TTL", policy.ttl.String())
			w.WriteHeader(200)
			_, _ = w.Write(b)
			return
		}

		buf := &bytes.Buffer{}
		cw := &captureWriter{ResponseWriter: w, buf: buf, code: 200}
		cw.Header().Set("X-Cache", "MISS")
		next.ServeHTTP(cw, r)
		if cw.code == 200 && buf.Len() > 0 && shouldCacheBody(r.URL.Path, buf.Bytes()) {
			s.cache.Set(key, buf.Bytes(), policy.ttl)
		}
	})
}

// shouldCacheBody skips caching play-URL payloads with no usable url,
// so a transient empty guest response cannot stick for the TTL window.
func shouldCacheBody(path string, body []byte) bool {
	if path != "/song/url" && path != "/song/url/v1" {
		return true
	}
	var payload struct {
		Data []struct {
			URL *string `json:"url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return true
	}
	for _, item := range payload.Data {
		if item.URL != nil && strings.TrimSpace(*item.URL) != "" {
			return true
		}
	}
	return false
}

type captureWriter struct {
	http.ResponseWriter
	buf  *bytes.Buffer
	code int
}

func (c *captureWriter) WriteHeader(code int) {
	c.code = code
	c.ResponseWriter.WriteHeader(code)
}

func (c *captureWriter) Write(b []byte) (int, error) {
	_, _ = c.buf.Write(b)
	return c.ResponseWriter.Write(b)
}

func isFalsey(v any) bool {
	switch t := v.(type) {
	case bool:
		return !t
	case string:
		return t == "false" || t == "0"
	default:
		return false
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(body)
}

func ClientIP(r *http.Request, cnIP string) string {
	ip := r.Header.Get("X-Real-IP")
	if ip == "" {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			ip = host
		} else {
			ip = r.RemoteAddr
		}
	}
	ip = strings.TrimPrefix(ip, "::ffff:")
	if ip == "::1" || ip == "127.0.0.1" {
		return cnIP
	}
	return ip
}
