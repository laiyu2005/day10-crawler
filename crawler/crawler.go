package crawler

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Result 收集结果
type Result struct {
	URL    string
	Status int
	Error  error
}

// CheckURL 同步检测（优化后）
func CheckURL(ctx context.Context, url string) Result {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return Result{URL: url, Error: fmt.Errorf("创建请求失败: %w", err)}
	}
	// 显式设置 Client 超时（与 ctx 超时协调，这里保持 5 秒）
	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return Result{URL: url, Error: fmt.Errorf("请求失败: %w", err)}
	}
	defer resp.Body.Close() // 确保关闭响应体
	return Result{URL: url, Status: resp.StatusCode}
}

// ConcurrentCheck 并发检测
func ConcurrentCheck(ctx context.Context, urls []string, maxConcurrency int) []Result {
	results := make([]Result, 0, len(urls))
	ch := make(chan Result, len(urls))           // 结果通道
	limit := make(chan struct{}, maxConcurrency) // 缓冲通道限速
	var wg sync.WaitGroup

	for _, u := range urls {
		wg.Add(1)
		limit <- struct{}{} // 占用一个位置
		go func(url string) {
			defer wg.Done()
			defer func() { <-limit }() // 释放位置
			ch <- CheckURL(ctx, url)
		}(u)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for r := range ch {
		results = append(results, r)
	}
	return results
}
