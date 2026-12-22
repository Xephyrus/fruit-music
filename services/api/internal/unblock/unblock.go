package unblock

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fruit-music/services/api/internal/config"
	"fruit-music/services/api/internal/netease"
	"fruit-music/services/api/internal/query"
)

// MatchSong tries third-party unlock sources when NetEase URL is unavailable.
// Aligns with unblockmusic-utils matchID surface used by api-enhanced.
func MatchSong(q query.Q, cli *netease.Client) (*netease.Result, error) {
	id := q.String("id")
	if id == "" {
		return &netease.Result{Status: 400, Body: map[string]any{"code": 400, "msg": "id required"}}, fmt.Errorf("id required")
	}

	level := q.String("level", "exhigh")
	encodeType := "mp3"
	switch level {
	case "lossless", "hires", "jymaster":
		encodeType = "flac"
	}
	// First try official URL
	official, _ := cli.RequestMap("/api/song/enhance/player/url/v1", map[string]any{
		"ids": fmt.Sprintf("[%s]", id), "level": level, "encodeType": encodeType,
	}, "xeapi", q, false)

	needUnblock := true
	if official != nil {
		if data, ok := official.Body["data"].([]any); ok && len(data) > 0 {
			if song, ok := data[0].(map[string]any); ok {
				urlStr, _ := song["url"].(string)
				fee, _ := song["fee"].(float64)
				trial := song["freeTrialInfo"]
				if urlStr != "" && trial == nil && fee != 1 && fee != 4 {
					needUnblock = false
				}
			}
		}
	}

	if !needUnblock && q.String("unblock") != "true" {
		return official, nil
	}

	meta := fetchSongMeta(cli, q, id)
	sources := parseSources(q.String("source"))
	u, source, err := trySources(meta, sources)
	if err != nil {
		body := map[string]any{"code": 404, "msg": err.Error(), "data": []any{}}
		if official != nil {
			return &netease.Result{Status: 200, Body: map[string]any{
				"code": 200, "data": []any{map[string]any{"id": jsonNumber(id), "url": nil, "msg": err.Error()}},
			}, Cookie: official.Cookie}, nil
		}
		return &netease.Result{Status: 200, Body: body}, nil
	}

	proxyURL := ""
	env := config.GetEnv()
	if env.EnableProxy && env.ProxyURL != "" && strings.Contains(u, "kuwo") {
		proxyURL = env.ProxyURL + u
	}

	item := map[string]any{
		"id": jsonNumber(id), "url": u, "br": 320000, "size": 0, "md5": "", "code": 200,
		"expi": 1200, "type": "mp3", "fee": 0, "freeTrialInfo": nil, "level": "standard",
		"source": source,
	}
	if proxyURL != "" {
		item["proxyUrl"] = proxyURL
	}
	return &netease.Result{
		Status: 200,
		Body:   map[string]any{"code": 200, "data": []any{item}},
		Cookie: nil,
	}, nil
}

func ApplyGeneral(q query.Q, cli *netease.Client, res *netease.Result) error {
	if res == nil || res.Body == nil {
		return nil
	}
	data, ok := res.Body["data"].([]any)
	if !ok || len(data) == 0 {
		return nil
	}
	song, ok := data[0].(map[string]any)
	if !ok {
		return nil
	}
	urlStr, _ := song["url"].(string)
	fee, _ := song["fee"].(float64)
	trial := song["freeTrialInfo"]
	if urlStr != "" && trial == nil && fee != 1 && fee != 4 {
		return nil
	}
	tmp, err := MatchSong(q, cli)
	if err != nil || tmp == nil {
		return err
	}
	if d, ok := tmp.Body["data"].([]any); ok && len(d) > 0 {
		if m, ok := d[0].(map[string]any); ok {
			if u, ok := m["url"].(string); ok && u != "" {
				song["url"] = u
				song["freeTrialInfo"] = nil
				if pu, ok := m["proxyUrl"]; ok {
					song["proxyUrl"] = pu
				}
			}
		}
	}
	return nil
}

type songMeta struct {
	ID     string
	Name   string
	Artist string
	Album  string
}

func fetchSongMeta(cli *netease.Client, q query.Q, id string) songMeta {
	meta := songMeta{ID: id, Name: q.String("name"), Artist: q.String("artist")}
	if cli == nil {
		return meta
	}
	res, err := cli.RequestMap("/api/v3/song/detail", map[string]any{
		"c": fmt.Sprintf(`[{"id":%s}]`, id),
	}, "", q, false)
	if err != nil || res == nil {
		return meta
	}
	if songs, ok := res.Body["songs"].([]any); ok && len(songs) > 0 {
		if s, ok := songs[0].(map[string]any); ok {
			meta.Name = fmt.Sprint(s["name"])
			if al, ok := s["al"].(map[string]any); ok {
				meta.Album = fmt.Sprint(al["name"])
			}
			if ar, ok := s["ar"].([]any); ok && len(ar) > 0 {
				if a, ok := ar[0].(map[string]any); ok {
					meta.Artist = fmt.Sprint(a["name"])
				}
			}
		}
	}
	return meta
}

func parseSources(s string) []string {
	defaults := []string{"kuwo", "kugou", "migu", "bilibili"}
	if s == "" {
		return defaults
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if config.GetEnv().FollowSourceOrder {
		return out
	}
	return out
}

func trySources(meta songMeta, sources []string) (string, string, error) {
	client := &http.Client{Timeout: 12 * time.Second}
	keyword := strings.TrimSpace(meta.Name + " " + meta.Artist)
	if keyword == "" {
		keyword = meta.ID
	}
	var errs []string
	for _, src := range sources {
		switch src {
		case "kuwo":
			if u, err := searchKuwo(client, keyword); err == nil && u != "" {
				return u, src, nil
			} else if err != nil {
				errs = append(errs, "kuwo:"+err.Error())
			}
		case "migu":
			if u, err := searchMigu(client, keyword); err == nil && u != "" {
				return u, src, nil
			} else if err != nil {
				errs = append(errs, "migu:"+err.Error())
			}
		default:
			errs = append(errs, src+":unsupported")
		}
	}
	return "", "", fmt.Errorf("unblock failed: %s", strings.Join(errs, "; "))
}

func searchKuwo(client *http.Client, keyword string) (string, error) {
	u := "https://search.kuwo.cn/r.s?all=" + url.QueryEscape(keyword) + "&ft=music&client=kt&cluster=0&rformat=json&encoding=utf8&pcmp4=1&vermerge=1&vipver=1&strategy=2012&devip=1"
	req, _ := http.NewRequest(http.MethodGet, u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	// kuwo sometimes returns JSON with single quotes; try soft parse
	text := strings.ReplaceAll(string(b), "'", "\"")
	var parsed map[string]any
	if err := json.Unmarshal([]byte(text), &parsed); err != nil {
		return "", err
	}
	abslist, _ := parsed["abslist"].([]any)
	if len(abslist) == 0 {
		return "", fmt.Errorf("no result")
	}
	item, _ := abslist[0].(map[string]any)
	musicRID := fmt.Sprint(item["MUSICRID"])
	musicRID = strings.TrimPrefix(musicRID, "MUSIC_")
	if musicRID == "" {
		return "", fmt.Errorf("no music rid")
	}
	play := fmt.Sprintf("https://antiserver.kuwo.cn/anti.s?type=convert_url3&rid=%s&format=mp3&response=url", musicRID)
	req2, _ := http.NewRequest(http.MethodGet, play, nil)
	req2.Header.Set("User-Agent", "Mozilla/5.0")
	resp2, err := client.Do(req2)
	if err != nil {
		return "", err
	}
	defer resp2.Body.Close()
	b2, _ := io.ReadAll(resp2.Body)
	playURL := strings.TrimSpace(string(b2))
	// sometimes json
	if strings.HasPrefix(playURL, "{") {
		var pj map[string]any
		if json.Unmarshal(b2, &pj) == nil {
			playURL = fmt.Sprint(pj["url"])
		}
	}
	if playURL == "" || !strings.HasPrefix(playURL, "http") {
		return "", fmt.Errorf("empty play url")
	}
	return playURL, nil
}

func searchMigu(client *http.Client, keyword string) (string, error) {
	u := "https://m.music.migu.cn/migu/remoting/scr_search_tag?keyword=" + url.QueryEscape(keyword) + "&pgc=1&rows=5&type=2"
	req, _ := http.NewRequest(http.MethodGet, u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Referer", "https://m.music.migu.cn")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var parsed map[string]any
	if err := json.Unmarshal(b, &parsed); err != nil {
		return "", err
	}
	musics, _ := parsed["musics"].([]any)
	if len(musics) == 0 {
		return "", fmt.Errorf("no result")
	}
	m, _ := musics[0].(map[string]any)
	for _, k := range []string{"mp3", "hqSong", "bqSong", "sqSong"} {
		if v := fmt.Sprint(m[k]); strings.HasPrefix(v, "http") {
			return v, nil
		}
	}
	return "", fmt.Errorf("no audio url")
}

func jsonNumber(id string) any {
	var n json.Number = json.Number(id)
	if f, err := n.Float64(); err == nil {
		return f
	}
	return id
}
