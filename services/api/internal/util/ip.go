package util

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type cidrRange struct {
	start, end, count uint32
}

var (
	ipOnce   sync.Once
	ipRanges []cidrRange
	ipTotal  uint64
)

func loadChinaIPRanges() {
	paths := []string{
		filepath.Join("data", "china_ip_ranges.txt"),
		filepath.Join("services", "api", "data", "china_ip_ranges.txt"),
		filepath.Join("..", "data", "china_ip_ranges.txt"),
		filepath.Join("..", "..", "data", "china_ip_ranges.txt"),
	}
	var f *os.File
	var err error
	for _, p := range paths {
		f, err = os.Open(p)
		if err == nil {
			break
		}
	}
	if f == nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		r, ok := parseCIDR(line)
		if !ok {
			continue
		}
		ipRanges = append(ipRanges, r)
		ipTotal += uint64(r.count)
	}
	if err := sc.Err(); err != nil {
		ipRanges = nil
		ipTotal = 0
	}
}

func parseCIDR(cidr string) (cidrRange, bool) {
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return cidrRange{}, false
	}
	prefix, err := strconv.Atoi(parts[1])
	if err != nil || prefix < 0 || prefix > 32 {
		return cidrRange{}, false
	}
	ip := ipToInt(parts[0])
	mask := uint32(0xffffffff) << (32 - prefix)
	if prefix == 0 {
		mask = 0
	}
	start := ip & mask
	end := start | (^mask)
	return cidrRange{start: start, end: end, count: end - start + 1}, true
}

func ipToInt(ip string) uint32 {
	var a, b, c, d uint32
	fmt.Sscanf(ip, "%d.%d.%d.%d", &a, &b, &c, &d)
	return (a << 24) | (b << 16) | (c << 8) | d
}

func intToIP(n uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d", n>>24, (n>>16)&0xff, (n>>8)&0xff, n&0xff)
}

func RandomChineseIP() string {
	ipOnce.Do(loadChinaIPRanges)
	if ipTotal == 0 || len(ipRanges) == 0 {
		return fmt.Sprintf("116.%d.%d.%d", 25+rand.Intn(70), 1+rand.Intn(255), 1+rand.Intn(255))
	}
	offset := rand.Uint64() % ipTotal
	for _, seg := range ipRanges {
		if offset < uint64(seg.count) {
			ipInt := seg.start + uint32(offset)
			return intToIP(ipInt)
		}
		offset -= uint64(seg.count)
	}
	return intToIP(ipRanges[len(ipRanges)-1].start)
}
