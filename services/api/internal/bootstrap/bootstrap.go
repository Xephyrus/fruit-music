package bootstrap

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"fruit-music/services/api/internal/config"
	ncrypto "fruit-music/services/api/internal/crypto"
	"fruit-music/services/api/internal/netease"
	"fruit-music/services/api/internal/query"
	"fruit-music/services/api/internal/util"
)

func EnsureAnonymousTokenFile() error {
	p := filepath.Join(os.TempDir(), "anonymous_token")
	if _, err := os.Stat(p); err != nil {
		return os.WriteFile(p, []byte(""), 0o644)
	}
	return nil
}

func Run(cli *netease.Client) error {
	if err := EnsureAnonymousTokenFile(); err != nil {
		return err
	}
	cli.CNIP = util.RandomChineseIP()
	cli.DeviceID = util.DeviceID()
	cli.LoadAnonymousToken()
	cli.LoadXeapiPublicKey()

	if cli.XeapiKey.PublicKey == "" || cli.XeapiKey.SK == "" {
		if err := refreshXeapiKey(cli); err != nil {
			fmt.Println("[bootstrap] xeapi key:", err)
		}
	}

	if err := registerAnonymous(cli); err != nil {
		fmt.Println("[bootstrap] anonymous:", err)
	} else {
		cli.LoadAnonymousToken()
	}

	if err := refreshXeapiKey(cli); err != nil {
		fmt.Println("[bootstrap] xeapi key refresh:", err)
	} else {
		cli.LoadXeapiPublicKey()
	}
	return nil
}

func registerAnonymous(cli *netease.Client) error {
	deviceID := util.GenerateDeviceID()
	util.SetDeviceID(deviceID)
	cli.DeviceID = deviceID

	data := map[string]any{"username": util.EncodeCloudUsername(deviceID)}
	res, err := cli.Request("/api/register/anonimous", data, config.CreateOption(query.Q{}, "xeapi", false))
	if res == nil {
		if err != nil {
			return err
		}
		return fmt.Errorf("nil result")
	}
	code, _ := res.Body["code"].(float64)
	if int(code) != 200 {
		return fmt.Errorf("anonymous register code=%v body=%v", res.Body["code"], res.Body)
	}
	cookieStr := strings.Join(res.Cookie, ";")
	obj := query.CookieToJSON(cookieStr)
	if musicA := obj["MUSIC_A"]; musicA != "" {
		p := filepath.Join(os.TempDir(), "anonymous_token")
		if err := os.WriteFile(p, []byte(musicA), 0o644); err != nil {
			return err
		}
		cli.AnonymousToken = musicA
	}
	return nil
}

func refreshXeapiKey(cli *netease.Client) error {
	nonce := randomNonce(16)
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	deviceID := cli.DeviceID
	currentVersion := cli.XeapiKey.Version

	tsNum, _ := strconv.ParseInt(timestamp, 10, 64)
	data := url.Values{}
	data.Set("appVersion", "9.5.61")
	data.Set("currentKeyVersion", currentVersion)
	data.Set("deviceId", deviceID)
	data.Set("nonce", nonce)
	data.Set("os", "android")
	data.Set("requestType", "active")
	data.Set("signature", ncrypto.XeapiSign(tsNum, nonce))
	data.Set("t1", "")
	data.Set("t2", "")
	data.Set("timestamp", timestamp)
	data.Set("uid", "")

	app := config.App()
	req, err := http.NewRequest(http.MethodPost, app.APIDomain+"/api/gorilla/anti/crawler/security/key/get", strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "NeteaseMusic/9.5.61.260802021928(9005061);Dalvik/2.1.0 (Linux; U; Android 12; HBN-AL00 Build/cd737a2.0)")
	if deviceID != "" {
		req.Header.Set("Cookie", "deviceId="+url.QueryEscape(deviceID))
	}
	resp, err := cli.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var parsed struct {
		Code int `json:"code"`
		Data struct {
			EncryptedData string          `json:"encryptedData"`
			Signature     string          `json:"signature"`
			Timestamp     json.RawMessage `json:"timestamp"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return err
	}
	if parsed.Code != 200 || parsed.Data.EncryptedData == "" {
		return fmt.Errorf("xeapi public key request failed: %s", string(body))
	}
	tsStr := strings.Trim(string(parsed.Data.Timestamp), `"`)
	tsResp, _ := strconv.ParseInt(tsStr, 10, 64)
	if parsed.Data.Signature == "" || ncrypto.XeapiSign(tsResp, nonce) != parsed.Data.Signature {
		return fmt.Errorf("xeapi public key response signature mismatch")
	}
	pk, err := ncrypto.XeapiDecryptPublicKey(parsed.Data.EncryptedData)
	if err != nil {
		return err
	}
	state := ncrypto.PublicKeyState{
		PublicKey: fmt.Sprint(pk["publicKey"]),
		Version:   fmt.Sprint(pk["version"]),
		SK:        fmt.Sprint(pk["sk"]),
	}
	if state.SK == "" && cli.XeapiKey.SK != "" {
		state.SK = cli.XeapiKey.SK
	}
	if state.SK == "" {
		return fmt.Errorf("xeapi public key response missing sk")
	}
	cli.XeapiKey = state
	b, _ := json.Marshal(state)
	return os.WriteFile(filepath.Join(os.TempDir(), "xeapi_public_key"), b, 0o644)
}

func randomNonce(n int) string {
	rb := make([]byte, n)
	_, _ = rand.Read(rb)
	b := make([]byte, n)
	for i := range b {
		b[i] = '0' + rb[i]%10
	}
	return string(b)
}
