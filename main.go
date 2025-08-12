package main

import (
	"context"
	"fmt"
	"os"      // 新增：用于文件操作
	"strings" // 新增：用于字符串处理
	"time"

	"day10/crawler/crawler"
)

func main() {
	fmt.Println("=== 并发 URL 状态检测器 ===")
	// 从文件读取URL列表
	data, err := os.ReadFile("urls.txt")
	if err != nil {
		fmt.Printf("读取URL文件失败: %v\n", err)
		return
	}

	// 处理读取到的数据
	urls := strings.Split(strings.TrimSpace(string(data)), "\n")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	results := crawler.ConcurrentCheck(ctx, urls, 3) // 最多 3 并发
	for _, r := range results {
		if r.Error != nil {
			fmt.Printf("%-30s ERROR: %v\n", r.URL, r.Error)
		} else {
			fmt.Printf("%-30s %d\n", r.URL, r.Status)
		}
	}
}
