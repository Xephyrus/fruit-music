package netease

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	mrand "math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"fruit-music/services/api/internal/config"
	ncrypto "fruit-music/services/api/internal/crypto"
	"fruit-music/services/api/internal/query"
)

type Result struct {
	Status int
	Body   map[string]any
	Cookie []string
	Raw    any
}

func (r *Result) Error() string {
	if r == nil {
		return "nil result"
	}
	b, _ := json.Marshal(r.Body)
	return fmt.Sprintf("status=%d body=%s", r.Status, string(b))
}

type Client struct {
	HTTP           *http.Client
	AnonymousToken string
	DeviceID       string
	CNIP           string
	XeapiKey       ncrypto.PublicKeyState

	mu            sync.Mutex
	xeapiSessionID  string
	xeapiSessionKey string
	wnmcid          string
}

var specialStatus = map[int]struct{}{
	201: {}, 302: {}, 400: {}, 502: {}, 800: {}, 801: {}, 802: {}, 803: {},
}

var osMap = map[string]map[string]string{
	"pc": {
		"os": "pc", "appver": "3.1.17.204416",
		"osver": "Microsoft-Windows-10-Professional-build-19045-64bit", "channel": "netease",
	},
	"linux": {
		"os": "linux", "appver": "1.2.1.0428", "osver": "Deepin 20.9", "channel": "netease",
	},
	"android": {
		"os": "android", "appver": "8.20.20.231215173437", "osver": "14", "channel": "xiaomi",
	},
	"iphone": {
		"os": "iPhone OS", "appver": "9.0.90", "osver": "16.2", "channel": "distribution",
	},
	"osx": {
		"os": "osx", "appver": "3.1.10.5100", "osver": "15.5", "channel": "netease",
	},
}

func NewClient() *Client {
	wn := randomWNMCID()
	return &Client{
		HTTP: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&net.Dialer{
					Timeout:   10 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				MaxIdleConns:        100,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
		wnmcid: wn,
	}
}

func randomWNMCID() string {
	const chars = "abcdefghijklmnopqrstuvwxyz"
	b := make([]byte, 6)
	for i := range b {
		b[i] = chars[mrand.Intn(len(chars))]
	}
	return fmt.Sprintf("%s.%d.01.0", string(b), time.Now().UnixMilli())
}

func (c *Client) LoadAnonymousToken() {
	p := filepath.Join(os.TempDir(), "anonymous_token")
	b, err := os.ReadFile(p)
	if err == nil {
		c.AnonymousToken = string(b)
	}
}

func (c *Client) LoadXeapiPublicKey() {
	p := filepath.Join(os.TempDir(), "xeapi_public_key")
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var state ncrypto.PublicKeyState
	if json.Unmarshal(b, &state) == nil && state.PublicKey != "" {
		c.XeapiKey = state
		return
	}
	var m map[string]any
	if json.Unmarshal(b, &m) == nil {
		c.XeapiKey = ncrypto.PublicKeyStateFromMap(m)
	}
}

func chooseUA(cryptoMode, uaType string) string {
	switch cryptoMode {
	case "weapi":
		return "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36 Edg/124.0.0.0"
	case "linuxapi":
		return "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/60.0.3112.90 Safari/537.36"
	case "api":
		if uaType == "android" {
			return "NeteaseMusic/9.5.61.260802021928(9005061);Dalvik/2.1.0 (Linux; U; Android 12; HBN-AL00 Build/cd737a2.0)"
		}
		if uaType == "iphone" {
			return "NeteaseMusic 9.0.90/5038 (iPhone; iOS 16.2; zh_CN)"
		}
		return "Mozilla/5.0 (Windows NT 10.0; WOW64) AppleWebKit/537.36 (KHTML, like Gecko) Safari/537.36 Chrome/91.0.4472.164 NeteaseMusicDesktop/3.1.29.205117"
	}
	return ""
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (c *Client) processCookie(cookie map[string]string, uri string) map[string]string {
	if cookie == nil {
		cookie = map[string]string{}
	}
	out := map[string]string{}
	for k, v := range cookie {
		out[k] = v
	}
	osName := out["os"]
	osInfo := osMap["pc"]
	if v, ok := osMap[osName]; ok {
		osInfo = v
	}
	ntes := out["_ntes_nuid"]
	if ntes == "" {
		ntes = randomHex(16)
	}
	out["__remember_me"] = "true"
	out["ntes_kaola_ad"] = "1"
	out["_ntes_nuid"] = ntes
	if out["_ntes_nnid"] == "" {
		out["_ntes_nnid"] = fmt.Sprintf("%s,%d", ntes, time.Now().UnixMilli())
	}
	if out["WNMCID"] == "" {
		out["WNMCID"] = c.wnmcid
	}
	if out["WEVNSM"] == "" {
		out["WEVNSM"] = "1.0.0"
	}
	if out["osver"] == "" {
		out["osver"] = osInfo["osver"]
	}
	if out["deviceId"] == "" {
		out["deviceId"] = c.DeviceID
	}
	if out["os"] == "" {
		out["os"] = osInfo["os"]
	}
	if out["channel"] == "" {
		out["channel"] = osInfo["channel"]
	}
	if out["appver"] == "" {
		out["appver"] = osInfo["appver"]
	}
	if !strings.Contains(uri, "login") {
		out["NMTID"] = randomHex(8)
	}
	if out["MUSIC_U"] == "" {
		if out["MUSIC_A"] == "" {
			out["MUSIC_A"] = c.AnonymousToken
		}
	}
	return out
}

func createHeaderCookie(header map[string]string) string {
	parts := make([]string, 0, len(header))
	for k, v := range header {
		parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
	}
	return strings.Join(parts, "; ")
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

func (c *Client) Request(uri string, data map[string]any, opt config.Option) (*Result, error) {
	if data == nil {
		data = map[string]any{}
	}
	app := config.App()
	headers := map[string]string{}
	for k, v := range opt.Headers {
		headers[k] = v
	}
	ip := opt.RealIP
	if ip == "" {
		ip = opt.IP
	}
	if ip != "" {
		headers["X-Real-IP"] = ip
		headers["X-Forwarded-For"] = ip
	}

	cookie := map[string]string{}
	switch t := opt.Cookie.(type) {
	case map[string]string:
		cookie = t
	case map[string]any:
		for k, v := range t {
			cookie[k] = fmt.Sprint(v)
		}
	case string:
		cookie = query.CookieToJSON(t)
	}
	cookie = c.processCookie(cookie, uri)
	headers["Cookie"] = query.CookieObjToString(cookie)

	cryptoMode := opt.Crypto
	if cryptoMode == "" {
		if app.Encrypt {
			cryptoMode = "eapi"
		} else {
			cryptoMode = "api"
		}
	}

	er := app.EncryptResponse
	if opt.ER != nil {
		er = *opt.ER
	} else if v, ok := data["e_r"]; ok {
		er = toBool(v)
	}
	data["e_r"] = er

	csrf := cookie["__csrf"]
	var (
		reqURL      string
		encryptData map[string]string
		plainData   map[string]any
		useER       bool
		useXeapi    bool
		aeapi       bool
	)

	domain := opt.Domain
	switch cryptoMode {
	case "weapi":
		if domain == "" {
			domain = app.Domain
		}
		headers["Referer"] = domain
		if opt.UA != "" {
			headers["User-Agent"] = opt.UA
		} else {
			headers["User-Agent"] = chooseUA("weapi", "pc")
		}
		data["csrf_token"] = csrf
		encryptData = ncrypto.Weapi(data)
		reqURL = domain + "/weapi/" + uri[5:]
		useER = er
	case "linuxapi":
		if domain == "" {
			domain = app.Domain
		}
		if opt.UA != "" {
			headers["User-Agent"] = opt.UA
		} else {
			headers["User-Agent"] = chooseUA("linuxapi", "linux")
		}
		encryptData = ncrypto.LinuxAPI(map[string]any{
			"method": "POST",
			"url":    domain + uri,
			"params": data,
		})
		reqURL = domain + "/api/linux/forward"
	case "xeapi":
		if c.XeapiKey.PublicKey == "" {
			c.LoadXeapiPublicKey()
		}
		if c.XeapiKey.PublicKey == "" {
			return nil, fmt.Errorf("xeapi public key is missing")
		}
		if domain == "" {
			domain = app.XeapiDomain
		}
		xeapiOs := "android"
		xeapiAppver := "9.1.65"
		xeapiOsver := "16"
		if cookie["os"] == "android" {
			if cookie["appver"] != "" {
				xeapiAppver = cookie["appver"]
			}
			if cookie["osver"] != "" {
				xeapiOsver = cookie["osver"]
			}
		}
		buildver := cookie["buildver"]
		if buildver == "" {
			buildver = strconv.FormatInt(time.Now().Unix(), 10)
			if len(buildver) > 10 {
				buildver = buildver[:10]
			}
		}
		if opt.UA != "" {
			headers["User-Agent"] = opt.UA
		} else {
			headers["User-Agent"] = chooseUA("api", "android")
		}
		headers["X-Client-Enc-State"] = "ENCRYPTED"
		headers["x-aeapi"] = "true"
		headers["content-type"] = "application/x-www-form-urlencoded;charset=utf-8"
		headers["x-deviceid"] = cookie["deviceId"]
		headers["x-os"] = xeapiOs
		headers["x-osver"] = xeapiOsver
		headers["x-appver"] = xeapiAppver
		headers["x-sdeviceid"] = firstNonEmpty(cookie["sDeviceId"], cookie["deviceId"])
		headers["x-buildver"] = buildver
		if cookie["MUSIC_U"] != "" {
			headers["x-music-u"] = cookie["MUSIC_U"]
		}
		xeapiCookie := map[string]string{}
		for k, v := range cookie {
			xeapiCookie[k] = v
		}
		xeapiCookie["os"] = xeapiOs
		xeapiCookie["osver"] = xeapiOsver
		xeapiCookie["appver"] = xeapiAppver
		xeapiCookie["buildver"] = buildver
		xeapiCookie["sDeviceId"] = firstNonEmpty(cookie["sDeviceId"], cookie["deviceId"])
		headers["Cookie"] = query.CookieObjToString(xeapiCookie)
		reqURL = domain + "/xeapi/" + uri[5:]
		c.mu.Lock()
		sid, skey := c.xeapiSessionID, c.xeapiSessionKey
		c.mu.Unlock()
		var err error
		encryptData, err = ncrypto.Xeapi(uri, data, ncrypto.XeapiOptions{
			PublicKeyState: c.XeapiKey,
			SessionID:      sid,
			SessionKey:     skey,
			OS:             xeapiOs,
		})
		if err != nil {
			return nil, err
		}
		useXeapi = true
	case "eapi", "api":
		header := map[string]string{
			"osver":      cookie["osver"],
			"deviceId":   cookie["deviceId"],
			"os":         cookie["os"],
			"appver":     cookie["appver"],
			"versioncode": firstNonEmpty(cookie["versioncode"], "140"),
			"mobilename": cookie["mobilename"],
			"buildver": firstNonEmpty(cookie["buildver"], func() string {
				s := strconv.FormatInt(time.Now().Unix(), 10)
				if len(s) > 10 {
					return s[:10]
				}
				return s
			}()),
			"resolution": firstNonEmpty(cookie["resolution"], "1920x1080"),
			"__csrf":     csrf,
			"channel":    cookie["channel"],
			"requestId":  fmt.Sprintf("%d_%04d", time.Now().UnixMilli(), mrand.Intn(1000)),
		}
		if cookie["MUSIC_U"] != "" {
			header["MUSIC_U"] = cookie["MUSIC_U"]
		}
		if cookie["MUSIC_A"] != "" {
			header["MUSIC_A"] = cookie["MUSIC_A"]
		}
		headers["Cookie"] = createHeaderCookie(header)
		if opt.UA != "" {
			headers["User-Agent"] = opt.UA
		} else if cookie["os"] == "osx" {
			headers["User-Agent"] = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
		} else {
			headers["User-Agent"] = chooseUA("api", "iphone")
		}
		if cryptoMode == "eapi" {
			if domain == "" {
				domain = app.EapiDomain
			}
			data["header"] = header
			encryptData = ncrypto.Eapi(uri, data)
			reqURL = domain + "/eapi/" + uri[5:]
			useER = er
		} else {
			if domain == "" {
				domain = app.APIDomain
			}
			reqURL = domain + uri
			plainData = data
		}
	default:
		return nil, fmt.Errorf("unknown crypto: %s", cryptoMode)
	}

	var bodyReader io.Reader
	if encryptData != nil {
		vals := url.Values{}
		for k, v := range encryptData {
			vals.Set(k, v)
		}
		bodyReader = strings.NewReader(vals.Encode())
		if headers["Content-Type"] == "" && headers["content-type"] == "" {
			headers["Content-Type"] = "application/x-www-form-urlencoded"
		}
	} else if plainData != nil {
		vals := url.Values{}
		for k, v := range plainData {
			vals.Set(k, fmt.Sprint(v))
		}
		bodyReader = strings.NewReader(vals.Encode())
		headers["Content-Type"] = "application/x-www-form-urlencoded"
	}

	req, err := http.NewRequest(http.MethodPost, reqURL, bodyReader)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := c.HTTP
	if opt.TimeoutMS > 0 {
		client = &http.Client{Timeout: time.Duration(opt.TimeoutMS) * time.Millisecond, Transport: c.HTTP.Transport}
	}
	if opt.Proxy != "" {
		if u, err := url.Parse(opt.Proxy); err == nil && u.Host != "" {
			tr := c.HTTP.Transport.(*http.Transport).Clone()
			tr.Proxy = http.ProxyURL(u)
			client = &http.Client{Timeout: client.Timeout, Transport: tr}
		}
	}

	resp, err := client.Do(req)
	answer := &Result{Status: 500, Body: map[string]any{}, Cookie: []string{}}
	if err != nil {
		answer.Status = 502
		answer.Body = map[string]any{"code": 502, "msg": err.Error()}
		return answer, answer
	}
	defer resp.Body.Close()
	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		answer.Status = 502
		answer.Body = map[string]any{"code": 502, "msg": err.Error()}
		return answer, answer
	}
	for _, ckv := range resp.Header.Values("Set-Cookie") {
		answer.Cookie = append(answer.Cookie, stripDomain(ckv))
	}

	tryParse := func() error {
		if useXeapi {
			if sid := resp.Header.Get("x-encr-ssid"); sid != "" {
				if skey := resp.Header.Get("x-encr-sskey"); skey != "" {
					c.mu.Lock()
					c.xeapiSessionID = sid
					c.xeapiSessionKey = skey
					c.mu.Unlock()
				}
			}
			v, err := ncrypto.XeapiResDecrypt(rawBody)
			if err != nil {
				return err
			}
			answer.Body = asMap(v)
			return nil
		}
		if useER {
			hexStr := strings.ToUpper(hex.EncodeToString(rawBody))
			v, err := ncrypto.EapiResDecrypt(hexStr, aeapi || headers["x-aeapi"] == "true")
			if err != nil {
				// try as plain json
				var plain map[string]any
				if json.Unmarshal(rawBody, &plain) == nil {
					answer.Body = plain
					return nil
				}
				return err
			}
			answer.Body = asMap(v)
			return nil
		}
		var plain map[string]any
		if err := json.Unmarshal(rawBody, &plain); err != nil {
			return err
		}
		answer.Body = plain
		return nil
	}

	if err := tryParse(); err != nil {
		answer.Body = map[string]any{"raw": string(rawBody)}
		answer.Status = resp.StatusCode
	} else {
		if code, ok := answer.Body["code"]; ok {
			answer.Body["code"] = toNumber(code)
		}
		code := 0
		if c, ok := answer.Body["code"].(float64); ok {
			code = int(c)
		} else if c, ok := answer.Body["code"].(int); ok {
			code = c
		}
		if code != 0 {
			answer.Status = code
		} else {
			answer.Status = resp.StatusCode
		}
		if _, ok := specialStatus[code]; ok {
			answer.Status = 200
		}
	}
	if answer.Status <= 100 || answer.Status >= 600 {
		answer.Status = 400
	}
	if answer.Status == 200 {
		return answer, nil
	}
	return answer, answer
}

func stripDomain(c string) string {
	parts := strings.Split(c, ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if strings.HasPrefix(strings.ToLower(p), "domain=") {
			continue
		}
		out = append(out, p)
	}
	return strings.Join(out, "; ")
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{"data": v}
}

func toNumber(v any) any {
	switch t := v.(type) {
	case float64:
		return t
	case int:
		return float64(t)
	case string:
		if n, err := strconv.ParseFloat(t, 64); err == nil {
			return n
		}
		return t
	case json.Number:
		if n, err := t.Float64(); err == nil {
			return n
		}
		return t.String()
	default:
		return v
	}
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// RequestMap is a helper for generated handlers using map data.
func (c *Client) RequestMap(uri string, data map[string]any, cryptoMode string, q query.Q, checkToken any) (*Result, error) {
	opt := config.CreateOption(q, cryptoMode, checkToken)
	if ip := q.String("_ip"); ip != "" {
		opt.IP = ip
	} else if opt.RandomCNIP && c.CNIP != "" {
		opt.IP = c.CNIP
	}
	return c.Request(uri, data, opt)
}

// Ensure unused import of bytes kept for potential future
var _ = bytes.NewReader
