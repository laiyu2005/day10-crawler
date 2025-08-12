| 概念              | 关键字/示例                                    | 白话解释              |
| --------------- | ----------------------------------------- | ----------------- |
| goroutine       | `go f()`                                  | 轻量级线程，成本极低        |
| channel         | `make(chan Result)`                       | goroutine 之间通信    |
| 缓冲 channel      | `make(chan Result, 3)`                    | 容量未满时不阻塞          |
| sync.WaitGroup  | `wg.Add(1)` / `wg.Done()` / `wg.Wait()`   | 等待一组 goroutine 结束 |
| context.Context | `ctx, cancel := context.WithTimeout(...)` | 控制超时/取消           |
| HTTP HEAD       | `http.Head(url)`                          | 只取响应头，节省流量        |
