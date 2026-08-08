package main

import "testing"

func TestParseIPv4(t *testing.T) {
	n, err := parseCIDR("192.168.1.0/24")
	if err != nil {
		t.Fatal(err)
	}
	if n.Network.String() != "192.168.1.0" {
		t.Errorf("网络地址错了: %s", n.Network)
	}
	if n.Broadcast.String() != "192.168.1.255" {
		t.Errorf("广播地址错了: %s", n.Broadcast)
	}
	if n.FirstHost.String() != "192.168.1.1" || n.LastHost.String() != "192.168.1.254" {
		t.Errorf("主机范围错了: %s - %s", n.FirstHost, n.LastHost)
	}
	if n.Total.Int64() != 256 || n.Usable.Int64() != 254 {
		t.Errorf("数量错了: total=%s usable=%s", n.Total, n.Usable)
	}
}

// 主机位不足的段不能算出 -2 这种负数
func TestSmallPrefix(t *testing.T) {
	for _, c := range []struct {
		cidr  string
		total int64
	}{
		{"10.0.0.1/32", 1},
		{"10.0.0.0/31", 2},
	} {
		n, err := parseCIDR(c.cidr)
		if err != nil {
			t.Fatal(err)
		}
		if n.Total.Int64() != c.total {
			t.Errorf("%s 总数应为 %d，得到 %s", c.cidr, c.total, n.Total)
		}
		if n.Usable.Sign() < 0 {
			t.Errorf("%s 可用数算成负的了: %s", c.cidr, n.Usable)
		}
	}
}

// 不带掩码的裸 IP 要能兜住
func TestBareIP(t *testing.T) {
	n, err := parseCIDR("8.8.8.8")
	if err != nil {
		t.Fatal(err)
	}
	if n.MaskBits != 32 {
		t.Errorf("裸 IP 应按 /32 处理，得到 /%d", n.MaskBits)
	}
}

func TestIPv6(t *testing.T) {
	n, err := parseCIDR("2001:db8::/120")
	if err != nil {
		t.Fatal(err)
	}
	if !n.IsIPv6 {
		t.Error("应该识别成 IPv6")
	}
	if n.Total.Int64() != 256 {
		t.Errorf("总数错了: %s", n.Total)
	}
	// v6 没广播地址，不能白扣 2 个
	if n.Usable.Int64() != 256 {
		t.Errorf("IPv6 可用数不该扣 2: %s", n.Usable)
	}
}

func TestBadInput(t *testing.T) {
	for _, s := range []string{"", "abc", "1.2.3.4/99", "192.168.1.0/"} {
		if _, err := parseCIDR(s); err == nil {
			t.Errorf("%q 应该报错", s)
		}
	}
}

func TestContains(t *testing.T) {
	ok, err := contains("10.0.0.0/8", "10.1.2.3")
	if err != nil || !ok {
		t.Errorf("10.1.2.3 该在 10/8 里, ok=%v err=%v", ok, err)
	}
	ok, _ = contains("10.0.0.0/8", "11.1.2.3")
	if ok {
		t.Error("11.1.2.3 不该在 10/8 里")
	}
	if _, err := contains("10.0.0.0/8", "不是IP"); err == nil {
		t.Error("坏 IP 应该报错")
	}
}

func TestSplit(t *testing.T) {
	subs, err := split("192.168.0.0/24", 26)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"192.168.0.0/26", "192.168.0.64/26", "192.168.0.128/26", "192.168.0.192/26"}
	if len(subs) != len(want) {
		t.Fatalf("子网数量错了: %d", len(subs))
	}
	for i := range want {
		if subs[i] != want[i] {
			t.Errorf("第 %d 个子网: 要 %s 得 %s", i, want[i], subs[i])
		}
	}
}

// 掩码变小或者相等都是没意义的，得拦住
func TestSplitReject(t *testing.T) {
	if _, err := split("192.168.0.0/24", 24); err == nil {
		t.Error("相同掩码应该报错")
	}
	if _, err := split("192.168.0.0/24", 16); err == nil {
		t.Error("更小的掩码应该报错")
	}
	// 这个如果不拦会直接切出 2^24 个，内存爆掉
	if _, err := split("10.0.0.0/8", 32); err == nil {
		t.Error("切太碎应该被拦下来")
	}
}

func TestOverlap(t *testing.T) {
	ok, err := overlap("10.0.0.0/8", "10.1.0.0/16")
	if err != nil || !ok {
		t.Errorf("这俩该重叠, ok=%v err=%v", ok, err)
	}
	ok, _ = overlap("10.0.0.0/8", "192.168.0.0/16")
	if ok {
		t.Error("这俩不该重叠")
	}
}
