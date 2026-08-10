package netease_test

import (
	"os"
	"testing"

	"fruit-music/services/api/internal/bootstrap"
	"fruit-music/services/api/internal/config"
	"fruit-music/services/api/internal/netease"
	"fruit-music/services/api/internal/query"
	"fruit-music/services/api/internal/util"
)

func TestLiveSearchAndLyric(t *testing.T) {
	if os.Getenv("FRUIT_LIVE") == "" {
		t.Skip("set FRUIT_LIVE=1 to run live NetEase tests")
	}
	_ = config.Load("internal/config/config.json")
	cli := netease.NewClient()
	cli.DeviceID = util.DeviceID()
	cli.CNIP = util.RandomChineseIP()
	_ = bootstrap.Run(cli)

	q := query.Q{}
	res, err := cli.RequestMap("/api/search/get", map[string]any{
		"s": "周杰伦", "type": 1, "limit": 2, "offset": 0,
	}, "", q, false)
	if err != nil && res == nil {
		t.Fatal(err)
	}
	if res.Body["code"].(float64) != 200 {
		t.Fatalf("search code=%v body=%v", res.Body["code"], res.Body)
	}

	ly, err := cli.RequestMap("/api/song/lyric", map[string]any{
		"id": "347230", "tv": -1, "lv": -1, "rv": -1, "kv": -1, "_nmclfl": 1,
	}, "", q, false)
	if err != nil && ly == nil {
		t.Fatal(err)
	}
	if ly.Body["code"].(float64) != 200 {
		t.Fatalf("lyric code=%v", ly.Body["code"])
	}
}
