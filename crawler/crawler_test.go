package crawler

import (
	"context"
	"net/http"
	"net/http/httptest" 
	"testing"
	"time"
)

func TestCheckURL(t *testing.T) {
	// 创建一个本地的测试HTTP服务器
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)  // 返回200状态码
	}))
	defer server.Close()  // 测试结束后关闭服务器

	// 使用测试服务器的URL而不是外部服务
	ctx := context.Background()
	res := CheckURL(ctx, server.URL)
	
	// 检查结果是否符合预期
	if res.Status != 200 || res.Error != nil {
		t.Fatalf("want 200,nil; got %+v", res)
	}
}

func TestConcurrentCheck(t *testing.T) {
	// 创建一个本地的测试HTTP服务器
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/status/200":
			w.WriteHeader(http.StatusOK)
		case "/status/404":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer testServer.Close()

	urls := []string{
		testServer.URL + "/status/200",  // 使用测试服务器的URL
		testServer.URL + "/status/404",  // 使用测试服务器的URL
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	res := ConcurrentCheck(ctx, urls, 2)
	if len(res) != 2 {
		t.Fatalf("want 2 results, got %d", len(res))
	}
	
	// 验证测试结果
	for _, r := range res {
		if r.URL == testServer.URL+"/status/200" && r.Status != 200 {
			t.Errorf("expected status 200 for %s, got %d", r.URL, r.Status)
		}
		if r.URL == testServer.URL+"/status/404" && r.Status != 404 {
			t.Errorf("expected status 404 for %s, got %d", r.URL, r.Status)
		}
	}
}