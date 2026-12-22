package server

import (
	"crypto/sha1"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// cachePolicy describes how long (and whether) a route may be cached.
type cachePolicy struct {
	ttl           time.Duration
	includeCookie bool
}

// Per-route TTLs. Zero ttl means do not cache.
func cachePolicyFor(path string) cachePolicy {
	switch {
	case path == "/lyric", strings.HasPrefix(path, "/lyric/"):
		// Lyrics rarely change.
		return cachePolicy{ttl: 24 * time.Hour, includeCookie: false}

	case path == "/song/detail":
		return cachePolicy{ttl: 6 * time.Hour, includeCookie: false}

	case path == "/banner":
		return cachePolicy{ttl: 15 * time.Minute, includeCookie: false}

	case path == "/playlist/detail":
		return cachePolicy{ttl: 30 * time.Minute, includeCookie: true}

	case path == "/personalized":
		return cachePolicy{ttl: 10 * time.Minute, includeCookie: true}

	case path == "/search", path == "/cloudsearch":
		return cachePolicy{ttl: 5 * time.Minute, includeCookie: false}

	case path == "/song/url", path == "/song/url/v1":
		// Play URLs expire; keep short and user-scoped.
		return cachePolicy{ttl: 10 * time.Minute, includeCookie: true}

	case path == "/user/detail", path == "/user/detail/new":
		return cachePolicy{ttl: 5 * time.Minute, includeCookie: true}

	case path == "/user/playlist", path == "/user/playlist/collect", path == "/likelist":
		// Library / liked lists are user-scoped and change when collecting.
		return cachePolicy{ttl: 2 * time.Minute, includeCookie: true}

	case path == "/user/level", path == "/user/subcount", path == "/user/account":
		return cachePolicy{ttl: 5 * time.Minute, includeCookie: true}

	case path == "/login/status":
		return cachePolicy{ttl: 30 * time.Second, includeCookie: true}

	case strings.HasPrefix(path, "/login"),
		strings.HasPrefix(path, "/captcha"),
		path == "/logout",
		path == "/register/anonimous":
		return cachePolicy{}

	default:
		// Mild default for other GETtable modules.
		return cachePolicy{ttl: 2 * time.Minute, includeCookie: true}
	}
}

func cacheKey(r *http.Request, includeCookie bool) string {
	u := *r.URL
	q := u.Query()
	// Volatile / client-only params must not bust shared caches.
	q.Del("timestamp")
	q.Del("_")
	q.Del("noCache")
	// Cookie is either in the key or intentionally omitted for public content.
	if !includeCookie {
		q.Del("cookie")
	}
	u.RawQuery = q.Encode()

	h := sha1.New()
	_, _ = io.WriteString(h, r.Method+"|"+u.Path+"?"+stableQuery(q))
	if includeCookie {
		_, _ = io.WriteString(h, "|"+r.Header.Get("Cookie"))
		if c := q.Get("cookie"); c != "" {
			_, _ = io.WriteString(h, "|"+c)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func stableQuery(q url.Values) string {
	if len(q) == 0 {
		return ""
	}
	// url.Values.Encode already sorts keys.
	cp := url.Values{}
	for k, vs := range q {
		if k == "cookie" {
			continue // folded into hash separately when includeCookie
		}
		cp[k] = vs
	}
	return cp.Encode()
}

type memoryCache struct {
	mu   sync.Mutex
	data map[string]cacheItem
}

type cacheItem struct {
	expire time.Time
	body   []byte
}

func newMemoryCache() *memoryCache {
	return &memoryCache{data: map[string]cacheItem{}}
}

func (c *memoryCache) Get(k string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.data[k]
	if !ok || time.Now().After(it.expire) {
		delete(c.data, k)
		return nil, false
	}
	return it.body, true
}

func (c *memoryCache) Set(k string, b []byte, ttl time.Duration) {
	if ttl <= 0 || len(b) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.data) > 4096 {
		c.pruneLocked()
	}
	cp := make([]byte, len(b))
	copy(cp, b)
	c.data[k] = cacheItem{expire: time.Now().Add(ttl), body: cp}
}

func (c *memoryCache) pruneLocked() {
	now := time.Now()
	for k, it := range c.data {
		if now.After(it.expire) {
			delete(c.data, k)
		}
	}
}
