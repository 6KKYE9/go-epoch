// go-epoch：Unix 时间戳与可读时间互转（标准库实现）。
// 用法：
//   go run .              # 显示当前时间及其时间戳
//   go run . 1700000000   # 时间戳 -> 时间
//   go run . "2026-08-07 12:00:00"   # 时间 -> 时间戳
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	utc := flag.Bool("utc", false, "使用 UTC 而非本地时区")
	flag.Parse()

	loc := time.Local
	if *utc {
		loc = time.UTC
	}

	args := flag.Args()
	if len(args) == 0 {
		now := time.Now().In(loc)
		fmt.Printf("当前时间 : %s\n", now.Format("2006-01-02 15:04:05"))
		fmt.Printf("Unix 秒  : %d\n", now.Unix())
		fmt.Printf("Unix 毫秒: %d\n", now.UnixMilli())
		return
	}

	arg := args[0]
	// 尝试解析为时间戳（纯数字）
	if ts, err := strconv.ParseInt(arg, 10, 64); err == nil {
		var t time.Time
		switch {
		case ts > 1e12: // 毫秒
			t = time.UnixMilli(ts)
		case ts > 1e10: // 微秒近似按秒处理会溢出，这里仅支持秒/毫秒
			t = time.Unix(0, ts*int64(time.Microsecond))
		default: // 秒
			t = time.Unix(ts, 0)
		}
		t = t.In(loc)
		fmt.Printf("时间戳 %d -> %s (Unix %d)\n", ts, t.Format("2006-01-02 15:04:05 Mon"), t.Unix())
		return
	}

	// 尝试解析为时间
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
		time.RFC3339,
	} {
		if t, err := time.ParseInLocation(layout, arg, loc); err == nil {
			fmt.Printf("时间 %s -> Unix 秒 %d，毫秒 %d\n", arg, t.Unix(), t.UnixMilli())
			return
		}
	}
	fmt.Fprintln(os.Stderr, "无法识别：既不是时间戳也不是已知格式的时间（支持 2006-01-02 15:04:05 等）")
	os.Exit(1)
}
