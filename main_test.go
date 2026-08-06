package main

import (
	"testing"
	"time"
)

func TestTimestampToTime(t *testing.T) {
	// 1700000000 -> 2023-11-14 22:13:20 UTC
	tm := time.Unix(1700000000, 0).UTC()
	if tm.Format("2006-01-02 15:04:05") != "2023-11-14 22:13:20" {
		t.Fatalf("时间戳转换错误: %s", tm.Format("2006-01-02 15:04:05"))
	}
}

func TestTimeToTimestamp(t *testing.T) {
	layout := "2006-01-02 15:04:05"
	tm, err := time.Parse(layout, "2026-08-07 12:00:00") // 按 UTC 解析
	if err != nil {
		t.Fatalf("解析时间失败: %v", err)
	}
	if tm.Unix() != 1786104000 {
		t.Fatalf("时间转时间戳错误: %d (期望 1786104000)", tm.Unix())
	}
}

func TestRoundTrip(t *testing.T) {
	now := time.Now().Unix()
	tm := time.Unix(now, 0)
	if tm.Unix() != now {
		t.Fatal("时间戳往返应一致")
	}
}
