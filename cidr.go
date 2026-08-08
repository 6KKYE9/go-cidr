package main

import (
	"errors"
	"fmt"
	"math/big"
	"net"
	"strings"
)

// 一个网段算出来的各种信息，输出和测试都靠它
type NetInfo struct {
	CIDR      string
	Network   net.IP
	Broadcast net.IP
	FirstHost net.IP
	LastHost  net.IP
	Mask      net.IP
	MaskBits  int
	TotalBits int
	Total     *big.Int
	Usable    *big.Int
	IsIPv6    bool
}

var errBadCIDR = errors.New("网段格式不对，应该像 192.168.1.0/24")

func parseCIDR(s string) (*NetInfo, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errBadCIDR
	}
	// 允许只写 IP 不写掩码，按单机 /32 或 /128 处理
	if !strings.Contains(s, "/") {
		ip := net.ParseIP(s)
		if ip == nil {
			return nil, errBadCIDR
		}
		if ip.To4() != nil {
			s += "/32"
		} else {
			s += "/128"
		}
	}

	ip, ipnet, err := net.ParseCIDR(s)
	if err != nil {
		return nil, errBadCIDR
	}
	_ = ip

	ones, bits := ipnet.Mask.Size()
	if bits == 0 {
		return nil, errBadCIDR
	}

	info := &NetInfo{
		CIDR:      ipnet.String(),
		Network:   ipnet.IP,
		Mask:      net.IP(ipnet.Mask),
		MaskBits:  ones,
		TotalBits: bits,
		IsIPv6:    bits == 128,
	}

	hostBits := bits - ones
	info.Total = new(big.Int).Lsh(big.NewInt(1), uint(hostBits))

	info.Broadcast = lastAddr(ipnet)

	// /31 /32（v6 是 /127 /128）没有可用主机区间，直接把整段当可用
	if hostBits <= 1 {
		info.FirstHost = dup(ipnet.IP)
		info.LastHost = dup(info.Broadcast)
		info.Usable = new(big.Int).Set(info.Total)
	} else {
		info.FirstHost = incIP(ipnet.IP)
		info.LastHost = decIP(info.Broadcast)
		info.Usable = new(big.Int).Sub(info.Total, big.NewInt(2))
	}

	// IPv6 没有广播地址这个概念，留个末地址就行
	if info.IsIPv6 {
		info.Usable = new(big.Int).Set(info.Total)
		info.FirstHost = dup(ipnet.IP)
		info.LastHost = dup(info.Broadcast)
	}

	return info, nil
}

func dup(ip net.IP) net.IP {
	out := make(net.IP, len(ip))
	copy(out, ip)
	return out
}

// 网络地址按位或上掩码取反，就是这段的最后一个地址
func lastAddr(n *net.IPNet) net.IP {
	ip := dup(n.IP)
	for i := range ip {
		ip[i] |= ^n.Mask[i]
	}
	return ip
}

func incIP(ip net.IP) net.IP {
	out := dup(ip)
	for i := len(out) - 1; i >= 0; i-- {
		out[i]++
		if out[i] != 0 {
			break
		}
	}
	return out
}

func decIP(ip net.IP) net.IP {
	out := dup(ip)
	for i := len(out) - 1; i >= 0; i-- {
		if out[i] != 0 {
			out[i]--
			break
		}
		out[i] = 0xff
	}
	return out
}

// 判断某个 IP 在不在网段里
func contains(cidr, ipStr string) (bool, error) {
	_, ipnet, err := net.ParseCIDR(strings.TrimSpace(cidr))
	if err != nil {
		return false, errBadCIDR
	}
	ip := net.ParseIP(strings.TrimSpace(ipStr))
	if ip == nil {
		return false, fmt.Errorf("IP 格式不对: %s", ipStr)
	}
	return ipnet.Contains(ip), nil
}

// 把一个网段等分成 2^n 份子网
func split(cidr string, newPrefix int) ([]string, error) {
	_, ipnet, err := net.ParseCIDR(strings.TrimSpace(cidr))
	if err != nil {
		return nil, errBadCIDR
	}
	ones, bits := ipnet.Mask.Size()
	if newPrefix <= ones {
		return nil, fmt.Errorf("新掩码 /%d 必须比原来的 /%d 大", newPrefix, ones)
	}
	if newPrefix > bits {
		return nil, fmt.Errorf("新掩码 /%d 超出了地址长度 %d", newPrefix, bits)
	}
	// 切太碎会直接把内存吃光，加个上限
	shift := newPrefix - ones
	if shift > 16 {
		return nil, fmt.Errorf("一次要切 2^%d 个子网，太多了，最多 65536 个", shift)
	}

	count := 1 << shift
	step := new(big.Int).Lsh(big.NewInt(1), uint(bits-newPrefix))
	base := new(big.Int).SetBytes(ipnet.IP)

	out := make([]string, 0, count)
	byteLen := len(ipnet.IP)
	for i := 0; i < count; i++ {
		cur := new(big.Int).Add(base, new(big.Int).Mul(step, big.NewInt(int64(i))))
		out = append(out, fmt.Sprintf("%s/%d", bigToIP(cur, byteLen), newPrefix))
	}
	return out, nil
}

func bigToIP(n *big.Int, byteLen int) net.IP {
	b := n.Bytes()
	ip := make(net.IP, byteLen)
	copy(ip[byteLen-len(b):], b)
	return ip
}

// 两个网段有没有重叠
func overlap(a, b string) (bool, error) {
	_, na, err := net.ParseCIDR(strings.TrimSpace(a))
	if err != nil {
		return false, errBadCIDR
	}
	_, nb, err := net.ParseCIDR(strings.TrimSpace(b))
	if err != nil {
		return false, errBadCIDR
	}
	return na.Contains(nb.IP) || nb.Contains(na.IP), nil
}
