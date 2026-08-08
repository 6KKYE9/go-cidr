package main

import (
	"fmt"
	"os"
)

const usage = `go-cidr - IP 网段计算器

用法:
  go-cidr info <网段>            查看网段详情
  go-cidr has <网段> <IP>        判断 IP 是否在网段内
  go-cidr split <网段> <新掩码>  把网段等分成子网
  go-cidr overlap <网段A> <网段B> 判断两个网段是否重叠

例子:
  go-cidr info 192.168.1.0/24
  go-cidr has 10.0.0.0/8 10.1.2.3
  go-cidr split 192.168.0.0/24 26
  go-cidr overlap 10.0.0.0/8 10.1.0.0/16
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "info":
		err = runInfo(os.Args[2:])
	case "has":
		err = runHas(os.Args[2:])
	case "split":
		err = runSplit(os.Args[2:])
	case "overlap":
		err = runOverlap(os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "不认识的命令: %s\n\n", os.Args[1])
		fmt.Print(usage)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "出错:", err)
		os.Exit(1)
	}
}

func runInfo(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("需要一个网段参数")
	}
	n, err := parseCIDR(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("网段      %s\n", n.CIDR)
	fmt.Printf("网络地址  %s\n", n.Network)
	fmt.Printf("掩码      %s (/%d)\n", n.Mask, n.MaskBits)
	if !n.IsIPv6 {
		fmt.Printf("广播地址  %s\n", n.Broadcast)
	} else {
		fmt.Printf("末地址    %s\n", n.Broadcast)
	}
	fmt.Printf("地址范围  %s - %s\n", n.FirstHost, n.LastHost)
	fmt.Printf("地址总数  %s\n", n.Total)
	fmt.Printf("可用主机  %s\n", n.Usable)
	return nil
}

func runHas(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("需要网段和 IP 两个参数")
	}
	ok, err := contains(args[0], args[1])
	if err != nil {
		return err
	}
	if ok {
		fmt.Printf("%s 在 %s 里\n", args[1], args[0])
	} else {
		fmt.Printf("%s 不在 %s 里\n", args[1], args[0])
		os.Exit(2)
	}
	return nil
}

func runSplit(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("需要网段和新掩码两个参数")
	}
	var prefix int
	if _, err := fmt.Sscanf(args[1], "%d", &prefix); err != nil {
		return fmt.Errorf("新掩码要是个数字: %s", args[1])
	}
	subs, err := split(args[0], prefix)
	if err != nil {
		return err
	}
	for _, s := range subs {
		fmt.Println(s)
	}
	return nil
}

func runOverlap(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("需要两个网段参数")
	}
	ok, err := overlap(args[0], args[1])
	if err != nil {
		return err
	}
	if ok {
		fmt.Println("重叠")
	} else {
		fmt.Println("不重叠")
		os.Exit(2)
	}
	return nil
}
