package crypto

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	mrand "math/rand"
	"net/url"
	"strings"
)

const (
	iv         = "0102030405060708"
	presetKey  = "0CoJUm6Qyw8W8jud"
	linuxapiKey = "rFgB&h#%2?^eDg:Q"
	base62     = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	eapiKey    = "e82ckenh8dichen8"
	weapiPubPEM = `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQDgtQn2JZ34ZC28NWYpAUd98iZ37BUrX/aKzmFbt7clFSs6sXqHauqKWqdtLkF2KexO40H1YTX8z2lSgBBOAxLsvaklV8k4cBFK9snQXE9/DDaFt6Rr7iVZMldczhC0JNgTz+SHXT6CBHuX3e9SdB1Ua44oncaTWz7OBGLbCiK45wIDAQAB
-----END PUBLIC KEY-----`
	xeapiSignKey = "mUHCwVNWJbunMqAHf5MImuirT6plvs6VSFW62MGHstFQxhBGdEoIhLItH3djc4+FB/OKty3+lL2rGeoFBpVe5g=="
)

var (
	xeapiStaticKey, _ = hex.DecodeString("ab1d5a430f6bb04a3f01e81ddd72bd916d5ce591248ac128714806d7f8fb1b84")
	x25519SpkiPrefix  = []byte{0x30, 0x2a, 0x30, 0x05, 0x06, 0x03, 0x2b, 0x65, 0x6e, 0x03, 0x21, 0x00}
	weapiPubKey       *rsa.PublicKey
)

func init() {
	block, _ := pem.Decode([]byte(weapiPubPEM))
	if block == nil {
		panic("invalid weapi public key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		panic(err)
	}
	weapiPubKey = pub.(*rsa.PublicKey)
}

func aesEncryptCBC(plain, key, ivStr string) string {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		panic(err)
	}
	data := pkcs7Pad([]byte(plain), block.BlockSize())
	dst := make([]byte, len(data))
	mode := cipher.NewCBCEncrypter(block, []byte(ivStr))
	mode.CryptBlocks(dst, data)
	return base64.StdEncoding.EncodeToString(dst)
}

func aesEncryptECBHex(plain, key string) string {
	out := aesECBEncrypt([]byte(key), []byte(plain))
	return strings.ToUpper(hex.EncodeToString(out))
}

func aesECBEncrypt(key, plaintext []byte) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	data := pkcs7Pad(plaintext, block.BlockSize())
	dst := make([]byte, len(data))
	for i := 0; i < len(data); i += block.BlockSize() {
		block.Encrypt(dst[i:i+block.BlockSize()], data[i:i+block.BlockSize()])
	}
	return dst
}

func aesECBDecrypt(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(ciphertext)%block.BlockSize() != 0 {
		return nil, errors.New("ciphertext not multiple of block size")
	}
	dst := make([]byte, len(ciphertext))
	for i := 0; i < len(ciphertext); i += block.BlockSize() {
		block.Decrypt(dst[i:i+block.BlockSize()], ciphertext[i:i+block.BlockSize()])
	}
	return pkcs7Unpad(dst)
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - len(data)%blockSize
	return append(data, bytes.Repeat([]byte{byte(pad)}, pad)...)
}

func pkcs7Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty")
	}
	pad := int(data[len(data)-1])
	if pad == 0 || pad > len(data) {
		return nil, errors.New("bad padding")
	}
	return data[:len(data)-pad], nil
}

// rsaEncryptNoPadding matches node-forge encrypt(..., 'NONE').
func rsaEncryptNoPadding(message string, pub *rsa.PublicKey) string {
	m := new(big.Int).SetBytes([]byte(message))
	c := new(big.Int).Exp(m, big.NewInt(int64(pub.E)), pub.N)
	b := c.Bytes()
	k := (pub.N.BitLen() + 7) / 8
	if len(b) < k {
		padded := make([]byte, k)
		copy(padded[k-len(b):], b)
		b = padded
	}
	return hex.EncodeToString(b)
}

func Weapi(object any) map[string]string {
	text, _ := json.Marshal(object)
	var secretKey strings.Builder
	for i := 0; i < 16; i++ {
		secretKey.WriteByte(base62[mrand.Intn(62)])
	}
	sk := secretKey.String()
	params := aesEncryptCBC(aesEncryptCBC(string(text), presetKey, iv), sk, iv)
	// reverse secret key for RSA
	rev := []byte(sk)
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return map[string]string{
		"params":    params,
		"encSecKey": rsaEncryptNoPadding(string(rev), weapiPubKey),
	}
}

func LinuxAPI(object any) map[string]string {
	text, _ := json.Marshal(object)
	return map[string]string{
		"eparams": aesEncryptECBHex(string(text), linuxapiKey),
	}
}

func Eapi(apiURL string, object any) map[string]string {
	var text string
	switch t := object.(type) {
	case string:
		text = t
	default:
		b, _ := json.Marshal(object)
		text = string(b)
	}
	message := fmt.Sprintf("nobody%suse%smd5forencrypt", apiURL, text)
	sum := md5.Sum([]byte(message))
	digest := hex.EncodeToString(sum[:])
	data := fmt.Sprintf("%s-36cd479b6b5-%s-36cd479b6b5-%s", apiURL, text, digest)
	return map[string]string{
		"params": aesEncryptECBHex(data, eapiKey),
	}
}

func EapiResDecrypt(encryptedHex string, aeapi bool) (any, error) {
	raw, err := hex.DecodeString(strings.ToLower(encryptedHex))
	if err != nil {
		raw, err = hex.DecodeString(encryptedHex)
		if err != nil {
			return nil, err
		}
	}
	dec, err := aesECBDecrypt([]byte(eapiKey), raw)
	if err != nil {
		return nil, err
	}
	if aeapi {
		// CryptoJS WordArray -> Base64 of decrypted bytes, then gunzip that buffer.
		gr, err3 := gzip.NewReader(bytes.NewReader(dec))
		if err3 != nil {
			return nil, err3
		}
		defer gr.Close()
		out, err4 := io.ReadAll(gr)
		if err4 != nil {
			return nil, err4
		}
		var v any
		if err := json.Unmarshal(out, &v); err != nil {
			return nil, err
		}
		return v, nil
	}
	var v any
	if err := json.Unmarshal(dec, &v); err != nil {
		return nil, err
	}
	return v, nil
}

func Decrypt(cipherHex string) (string, error) {
	raw, err := hex.DecodeString(cipherHex)
	if err != nil {
		return "", err
	}
	dec, err := aesECBDecrypt([]byte(eapiKey), raw)
	if err != nil {
		return "", err
	}
	return string(dec), nil
}

func XeapiSign(timestamp int64, nonce string) string {
	mac := hmac.New(sha256.New, []byte(xeapiSignKey))
	_, _ = mac.Write(fmt.Appendf(nil, "%d%s", timestamp, nonce))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func deriveX25519AesKey(sharedSecret, ephemeralPublicKey []byte) []byte {
	if len(sharedSecret) == 0 {
		sharedSecret = make([]byte, 32)
	}
	prkMac := hmac.New(sha256.New, make([]byte, 32))
	_, _ = prkMac.Write(sharedSecret)
	prk := prkMac.Sum(nil)
	mac := hmac.New(sha256.New, prk)
	_, _ = mac.Write(append(ephemeralPublicKey, 1))
	return mac.Sum(nil)[:16]
}

func xeapiMidTransform(ciphertext []byte) []byte {
	random := make([]byte, 16)
	_, _ = rand.Read(random)
	xored := make([]byte, len(ciphertext))
	for i := 0; i < len(ciphertext); i++ {
		xored[i] = ciphertext[i] ^ random[i&0x0f]
	}
	b64 := []byte(base64.StdEncoding.EncodeToString(xored))
	rot := 0
	if len(b64) > 0 {
		rot = int(random[0]&0x0f) % len(b64)
	}
	out := make([]byte, 0, 16+len(b64))
	out = append(out, random...)
	out = append(out, b64[rot:]...)
	out = append(out, b64[:rot]...)
	return out
}

type PublicKeyState struct {
	PublicKey string `json:"publicKey"`
	Version   string `json:"version"`
	SK        string `json:"sk"`
}

func PublicKeyStateFromMap(m map[string]any) PublicKeyState {
	return PublicKeyState{
		PublicKey: fmt.Sprint(m["publicKey"]),
		Version:   fmt.Sprint(m["version"]),
		SK:        fmt.Sprint(m["sk"]),
	}
}

func xeapiEncryptS(dynamicKey []byte, publicKeyState PublicKeyState, osName string) ([]byte, error) {
	peerRaw, err := base64.StdEncoding.DecodeString(publicKeyState.PublicKey)
	if err != nil {
		return nil, err
	}
	curve := ecdh.X25519()
	peerKey, err := curve.NewPublicKey(peerRaw)
	if err != nil {
		return nil, fmt.Errorf("xeapi peer key: %w", err)
	}
	priv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	ephemeralRaw := priv.PublicKey().Bytes()
	shared, err := priv.ECDH(peerKey)
	if err != nil {
		return nil, err
	}
	aesKey := deriveX25519AesKey(shared, ephemeralRaw)
	iv := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain := fmt.Appendf(nil, "%s|%s|%s", base64.StdEncoding.EncodeToString(dynamicKey), osName, publicKeyState.SK)
	enc := gcm.Seal(nil, iv, plain, nil)
	out := make([]byte, 0, len(ephemeralRaw)+len(iv)+len(enc))
	out = append(out, ephemeralRaw...)
	out = append(out, iv...)
	out = append(out, enc...)
	return out, nil
}

func buildXeapiPlaintext(uri string, data map[string]any, method, contentType string) (string, error) {
	fields := map[string]any{}
	if contentType == "" {
		contentType = "application/x-www-form-urlencoded;charset=utf-8"
	}
	mediaType := strings.ToLower(strings.Split(contentType, ";")[0])
	if mediaType != "application/x-www-form-urlencoded" {
		fields["contentType"] = contentType
	}
	if method == "" {
		method = "POST"
	}
	if strings.ToUpper(method) != "POST" {
		fields["method"] = strings.ToUpper(method)
	}
	u, err := url.Parse(uri)
	if err != nil {
		u, _ = url.Parse("https://interface.music.163.com" + uri)
	}
	if !u.IsAbs() {
		u, _ = url.Parse("https://interface.music.163.com" + uri)
	}
	if u.RawQuery != "" {
		fields["queryString"] = u.RawQuery
	}
	if data != nil {
		bodyData := url.Values{}
		for k, v := range data {
			if k == "e_r" {
				continue
			}
			bodyData.Set(k, fmt.Sprint(v))
		}
		fields["body"] = base64.StdEncoding.EncodeToString([]byte(bodyData.Encode()))
	}
	qs, _ := fields["queryString"].(string)
	if qs != "" {
		fields["queryString"] = qs + "&e_r=true"
	} else {
		fields["queryString"] = "e_r=true"
	}
	b, err := json.Marshal(fields)
	return string(b), err
}

type XeapiOptions struct {
	PublicKeyState PublicKeyState
	SessionID      string
	SessionKey     string
	OS             string
	Method         string
	ContentType    string
}

func Xeapi(uri string, data map[string]any, opt XeapiOptions) (map[string]string, error) {
	if opt.PublicKeyState.PublicKey == "" {
		return nil, errors.New("xeapi publicKeyState is required")
	}
	var dynamicKey []byte
	if opt.SessionKey != "" {
		dynamicKey = []byte(opt.SessionKey)
	} else {
		dynamicKey = make([]byte, 16)
		_, _ = rand.Read(dynamicKey)
	}
	if opt.OS == "" {
		opt.OS = "android"
	}
	plaintext, err := buildXeapiPlaintext(uri, data, opt.Method, opt.ContentType)
	if err != nil {
		return nil, err
	}
	b := aesECBEncrypt(dynamicKey, xeapiMidTransform(aesECBEncrypt(xeapiStaticKey, []byte(plaintext))))
	s, err := xeapiEncryptS(dynamicKey, opt.PublicKeyState, opt.OS)
	if err != nil {
		return nil, err
	}
	sessionPart := ""
	if opt.SessionKey != "" {
		sessionPart = opt.SessionID
	}
	r := aesECBEncrypt(xeapiStaticKey, fmt.Appendf(nil, "%s|%s", opt.PublicKeyState.Version, sessionPart))
	return map[string]string{
		"B": base64.StdEncoding.EncodeToString(b),
		"S": base64.StdEncoding.EncodeToString(s),
		"R": base64.StdEncoding.EncodeToString(r),
	}, nil
}

func XeapiResDecrypt(body []byte) (any, error) {
	dec, err := aesECBDecrypt([]byte(eapiKey), body)
	if err != nil {
		return nil, err
	}
	plain := dec
	if len(dec) >= 2 && dec[0] == 0x1f && dec[1] == 0x8b {
		gr, err := gzip.NewReader(bytes.NewReader(dec))
		if err != nil {
			return nil, err
		}
		defer gr.Close()
		plain, err = io.ReadAll(gr)
		if err != nil {
			return nil, err
		}
	}
	var v any
	if err := json.Unmarshal(plain, &v); err != nil {
		return nil, err
	}
	return v, nil
}

func XeapiDecryptPublicKey(encryptedData string) (map[string]any, error) {
	raw, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return nil, err
	}
	dec, err := aesECBDecrypt(xeapiStaticKey, raw)
	if err != nil {
		return nil, err
	}
	var v map[string]any
	if err := json.Unmarshal(dec, &v); err != nil {
		return nil, err
	}
	return v, nil
}

func MD5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}
