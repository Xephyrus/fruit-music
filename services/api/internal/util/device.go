package util

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	deviceOnce sync.Once
	deviceID   string
)

func GenerateDeviceID() string {
	const hexChars = "0123456789ABCDEF"
	b := make([]byte, 52)
	for i := range b {
		b[i] = hexChars[rand.Intn(len(hexChars))]
	}
	return string(b)
}

func DeviceID() string {
	deviceOnce.Do(func() {
		p := filepath.Join("data", "deviceid.txt")
		if b, err := os.ReadFile(p); err == nil {
			s := strings.TrimSpace(string(b))
			if s != "" {
				deviceID = s
				return
			}
		}
		// also try module-relative data path
		candidates := []string{
			filepath.Join("services", "api", "data", "deviceid.txt"),
			filepath.Join("..", "data", "deviceid.txt"),
			filepath.Join("..", "..", "data", "deviceid.txt"),
		}
		for _, c := range candidates {
			if b, err := os.ReadFile(c); err == nil {
				s := strings.TrimSpace(string(b))
				if s != "" {
					deviceID = s
					return
				}
			}
		}
		deviceID = GenerateDeviceID()
	})
	return deviceID
}

func SetDeviceID(id string) {
	deviceOnce.Do(func() {})
	deviceID = id
}
