package module

import (
	"encoding/json"
	"fmt"
	"net/url"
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

// UserEvent forwards the pagination cursor the frontend needs. The generated
// spec only sent getcounts/total/fromRN, so every request returned the same
// first page regardless of lasttime/limit.
func UserEvent(q query.Q, cli *netease.Client) (*netease.Result, error) {
	uid := strings.TrimSpace(q.String("uid"))
	if uid == "" {
		return &netease.Result{
			Status: 400,
			Body:   map[string]any{"code": 400, "msg": "uid required"},
		}, fmt.Errorf("uid required")
	}
	limit := q.Int("limit", 30)
	if limit < 1 {
		limit = 30
	}
	if limit > 50 {
		limit = 50
	}
	data := map[string]any{
		"getcounts": true,
		"limit":     limit,
		"total":     false,
		"fromRN":    "true",
	}
	// Omitting `time` is required for the first page; sending -1 yields an
	// empty page from upstream. Subsequent pages use the returned cursor.
	if lasttime := strings.TrimSpace(q.String("lasttime")); lasttime != "" {
		data["time"] = q.Int("lasttime", -1)
	}
	res, err := cli.RequestMap("/api/event/get/"+url.PathEscape(uid), data, "", q, false)
	if res != nil && res.Body != nil {
		if events, ok := res.Body["events"].([]any); ok {
			compact := make([]map[string]any, 0, len(events))
			for _, raw := range events {
				if event, ok := raw.(map[string]any); ok {
					compact = append(compact, compactUserEvent(event))
				}
			}
			res.Body["events"] = compact
		}
	}
	return res, err
}

func pickEventFields(src map[string]any, keys ...string) map[string]any {
	out := make(map[string]any, len(keys))
	for _, key := range keys {
		if value, ok := src[key]; ok && value != nil {
			out[key] = value
		}
	}
	return out
}

func compactEventSong(song map[string]any) map[string]any {
	out := pickEventFields(song, "id", "name", "duration", "dt", "fee")
	if artists, ok := song["artists"].([]any); ok {
		slim := make([]map[string]any, 0, len(artists))
		for _, raw := range artists {
			if artist, ok := raw.(map[string]any); ok {
				if name, exists := artist["name"]; exists {
					slim = append(slim, map[string]any{"name": name})
				}
			}
		}
		out["artists"] = slim
	}
	if album, ok := song["album"].(map[string]any); ok {
		out["album"] = pickEventFields(album, "name", "picUrl", "picId", "picId_str")
	}
	return out
}

func compactUserEvent(event map[string]any) map[string]any {
	out := pickEventFields(event, "id", "eventTime", "showTime", "type", "typeDesc", "actName", "forwardCount")
	if info, ok := event["info"].(map[string]any); ok {
		out["info"] = pickEventFields(info, "likedCount", "commentCount", "shareCount")
	}
	if user, ok := event["user"].(map[string]any); ok {
		out["user"] = pickEventFields(user, "userId", "nickname", "avatarUrl")
	}
	if rawPics, ok := event["pics"].([]any); ok {
		pics := make([]map[string]any, 0, len(rawPics))
		for _, raw := range rawPics {
			if pic, ok := raw.(map[string]any); ok {
				pics = append(pics, pickEventFields(
					pic, "originUrl", "pcSquareUrl", "pcRectangleUrl", "rectangleUrl", "squareUrl", "width", "height",
				))
			}
		}
		out["pics"] = pics
	}
	switch raw := event["json"].(type) {
	case string:
		var payload map[string]any
		if json.Unmarshal([]byte(raw), &payload) != nil {
			out["json"] = raw
			break
		}
		out["json"] = compactEventPayload(payload)
	case map[string]any:
		out["json"] = compactEventPayload(raw)
	}
	return out
}

func compactEventPayload(payload map[string]any) map[string]any {
	out := pickEventFields(payload, "msg", "title")
	if song, ok := payload["song"].(map[string]any); ok {
		out["song"] = compactEventSong(song)
	}
	if playlist, ok := payload["playlist"].(map[string]any); ok {
		out["playlist"] = pickEventFields(playlist, "id", "name", "coverImgUrl", "trackCount", "playCount")
	}
	return out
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
