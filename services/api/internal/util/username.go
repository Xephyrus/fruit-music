package util

import (
	"crypto/md5"
	"encoding/base64"
)

// EncodeCloudUsername builds the anonymous register username from a device id.
func EncodeCloudUsername(deviceID string) string {
	const key = "3go8&$8*3*3h0k(2)2"
	xored := make([]byte, len(deviceID))
	for i := 0; i < len(deviceID); i++ {
		xored[i] = deviceID[i] ^ key[i%len(key)]
	}
	sum := md5.Sum(xored)
	b64Digest := base64.StdEncoding.EncodeToString(sum[:])
	combined := deviceID + " " + b64Digest
	return base64.StdEncoding.EncodeToString([]byte(combined))
}
