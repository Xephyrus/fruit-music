package module

import (
	"encoding/json"
	"fmt"
	"strings"

	ncrypto "fruit-music/services/api/internal/crypto"
	"fruit-music/services/api/internal/netease"
	"fruit-music/services/api/internal/query"
	"fruit-music/services/api/internal/unblock"
	"fruit-music/services/api/internal/util"
)

func Lyric(q query.Q, cli *netease.Client) (*netease.Result, error) {
	data := map[string]any{
		"id": q.String("id"), "tv": -1, "lv": -1, "rv": -1, "kv": -1, "_nmclfl": 1,
	}
	return cli.RequestMap("/api/song/lyric", data, "", q, false)
}

func Search(q query.Q, cli *netease.Client) (*netease.Result, error) {
	if q.String("type") == "2000" {
		data := map[string]any{
			"keyword": q.String("keywords"),
			"scene":   "normal",
			"limit":   q.Int("limit", 30),
			"offset":  q.Int("offset", 0),
		}
		return cli.RequestMap("/api/search/voice/get", data, "", q, false)
	}
	typ := q.Int("type", 1)
	data := map[string]any{
		"s": q.String("keywords"), "type": typ,
		"limit": q.Int("limit", 30), "offset": q.Int("offset", 0),
	}
	return cli.RequestMap("/api/search/get", data, "", q, false)
}

func PlaylistDetail(q query.Q, cli *netease.Client) (*netease.Result, error) {
	data := map[string]any{
		"id": q.String("id"), "n": 100000, "s": q.Int("s", 8),
	}
	return cli.RequestMap("/api/v6/playlist/detail", data, "", q, false)
}

func Personalized(q query.Q, cli *netease.Client) (*netease.Result, error) {
	data := map[string]any{"limit": q.Int("limit", 30), "offset": q.Int("offset", 0), "total": true, "n": 1000}
	return cli.RequestMap("/api/personalized/playlist", data, "", q, false)
}

func Banner(q query.Q, cli *netease.Client) (*netease.Result, error) {
	typ := map[string]string{"0": "pc", "1": "android", "2": "iphone", "3": "ipad"}
	t := typ[q.String("type", "0")]
	if t == "" {
		t = "pc"
	}
	return cli.RequestMap("/api/v2/banner/get", map[string]any{"clientType": t}, "", q, false)
}

func SongDetail(q query.Q, cli *netease.Client) (*netease.Result, error) {
	ids := strings.Split(q.String("ids"), ",")
	c := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" {
			c = append(c, map[string]any{"id": id})
		}
	}
	b, _ := json.Marshal(c)
	data := map[string]any{"c": string(b)}
	return cli.RequestMap("/api/v3/song/detail", data, "", q, false)
}

func LoginQRKey(q query.Q, cli *netease.Client) (*netease.Result, error) {
	res, err := cli.RequestMap("/api/login/qrcode/unikey", map[string]any{"type": 3}, "", q, false)
	if res == nil {
		return res, err
	}
	return &netease.Result{
		Status: 200,
		Body:   map[string]any{"data": res.Body, "code": 200},
		Cookie: res.Cookie,
	}, nil
}

func LoginQRCreate(q query.Q, cli *netease.Client) (*netease.Result, error) {
	key := q.String("key")
	qrurl := fmt.Sprintf("https://music.163.com/login?codekey=%s", key)
	data := map[string]any{"qrurl": qrurl}
	if q.String("qrimg") == "true" || q.Bool("qrimg", false) {
		data["qrimg"] = qrDataURL(qrurl)
	}
	return &netease.Result{Status: 200, Body: map[string]any{"code": 200, "data": data}, Cookie: []string{}}, nil
}

func LoginQRCheck(q query.Q, cli *netease.Client) (*netease.Result, error) {
	data := map[string]any{"key": q.String("key"), "type": 3}
	res, err := cli.RequestMap("/api/login/qrcode/client/login", data, "", q, false)
	// Cross-origin browsers often drop Set-Cookie on HTTP; expose pairs in body for the client jar.
	if res != nil && len(res.Cookie) > 0 {
		res.Body["cookie"] = cookieNameValues(res.Cookie)
	}
	return res, err
}

func cookieNameValues(setCookies []string) string {
	parts := make([]string, 0, len(setCookies))
	for _, c := range setCookies {
		seg := strings.TrimSpace(strings.SplitN(c, ";", 2)[0])
		if seg == "" || !strings.Contains(seg, "=") {
			continue
		}
		parts = append(parts, seg)
	}
	return strings.Join(parts, "; ")
}

func LoginCellphone(q query.Q, cli *netease.Client) (*netease.Result, error) {
	data := map[string]any{
		"phone":         q.String("phone"),
		"countrycode":   q.String("countrycode", "86"),
		"rememberLogin": "true",
	}
	captcha := q.String("captcha")
	if captcha != "" {
		data["captcha"] = captcha
	}
	// Captcha-only login must not send an empty MD5 password.
	password := q.String("md5_password")
	if password == "" {
		password = q.String("password")
		if password != "" {
			password = ncrypto.MD5Hex(password)
		}
	}
	if password != "" {
		data["password"] = password
	} else if captcha == "" {
		data["password"] = ncrypto.MD5Hex("")
	}
	res, err := cli.RequestMap("/api/w/login/cellphone", data, "weapi", q, false)
	if res != nil && len(res.Cookie) > 0 {
		res.Body["cookie"] = cookieNameValues(res.Cookie)
	}
	return res, err
}

func LoginStatus(q query.Q, cli *netease.Client) (*netease.Result, error) {
	res, err := cli.RequestMap("/api/w/nuser/account/get", map[string]any{}, "weapi", q, false)
	if res == nil {
		return res, err
	}
	return &netease.Result{
		Status: 200,
		Body: map[string]any{
			"data": res.Body,
			"code": 200,
		},
		Cookie: res.Cookie,
	}, nil
}

func Logout(q query.Q, cli *netease.Client) (*netease.Result, error) {
	return cli.RequestMap("/api/logout", map[string]any{}, "weapi", q, false)
}

func RegisterAnonimous(q query.Q, cli *netease.Client) (*netease.Result, error) {
	deviceID := util.GenerateDeviceID()
	util.SetDeviceID(deviceID)
	cli.DeviceID = deviceID
	username := util.EncodeCloudUsername(deviceID)
	res, err := cli.RequestMap("/api/register/anonimous", map[string]any{"username": username}, "xeapi", q, false)
	if res != nil {
		code, _ := res.Body["code"].(float64)
		if int(code) == 200 {
			res.Body["cookie"] = strings.Join(res.Cookie, ";")
		}
	}
	return res, err
}

func SongURLV1(q query.Q, cli *netease.Client) (*netease.Result, error) {
	if q.String("unblock") == "true" || q.Bool("unblock", false) {
		return unblock.MatchSong(q, cli)
	}
	level := q.String("level", "exhigh")
	// Guests / non-VIP: mp3 + exhigh works; flac encodeType often yields empty url.
	encodeType := q.String("encodeType", "")
	if encodeType == "" {
		switch level {
		case "lossless", "hires", "jymaster":
			encodeType = "flac"
		default:
			encodeType = "mp3"
		}
	}
	data := map[string]any{
		"ids":        fmt.Sprintf("[%s]", q.String("id")),
		"level":      level,
		"encodeType": encodeType,
	}
	if level == "sky" {
		data["immerseType"] = q.String("immerseType", "c51")
	}
	res, err := cli.RequestMap("/api/song/enhance/player/url/v1", data, "xeapi", q, false)
	if err != nil || res == nil {
		// fallback eapi when xeapi session/key unavailable
		return cli.RequestMap("/api/song/enhance/player/url/v1", data, "eapi", q, false)
	}
	return res, err
}

func SongURLMatch(q query.Q, cli *netease.Client) (*netease.Result, error) {
	return unblock.MatchSong(q, cli)
}
