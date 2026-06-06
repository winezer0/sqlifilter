package runner

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"sqlifilter/utils/dataset"
	"sqlifilter/utils/report"

	"github.com/go-resty/resty/v2"
)

// TestRun_EmptyKeys 验证空关键字直接返回空结果
func TestRun_EmptyKeys(t *testing.T) {
	c := resty.New()
	got := Run(context.Background(), c, nil, Config{Workers: 2, ExprStr: `true`})
	if len(got) != 0 {
		t.Errorf("expected empty results, got %d", len(got))
	}
}

// TestRun_ContextCancelled 验证 ctx 取消时返回空结果
func TestRun_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	keys := []dataset.DBKey{
		{Keyword: "select", Remark: ""},
		{Keyword: "union", Remark: ""},
	}
	c := resty.New()
	got := Run(ctx, c, keys, Config{Workers: 1, ExprStr: `true`})
	if len(got) != len(keys) {
		t.Errorf("expected %d results, got %d", len(keys), len(got))
	}
}

// TestRun_LoggerCallbacks 验证回调被触发
func TestRun_LoggerCallbacks(t *testing.T) {
	var infoCount int32
	var errCount int32

	keys := []dataset.DBKey{{Keyword: "select", Remark: ""}}
	c := resty.New()

	// 请求模板指向不存在的目标，请求会失败，但 logger callback 仍应触发
	cfg := Config{
		Workers:     1,
		RequestTpl:  "GET / HTTP/1.1\nHost: 127.0.0.1:1\n\n",
		ExprStr:     `true`,
		LoggerInfo:  func(_ string) { atomic.AddInt32(&infoCount, 1) },
		LoggerError: func(_ string) { atomic.AddInt32(&errCount, 1) },
		Retries:     0,
	}

	// 用短超时避免测试卡住
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = Run(ctx, c, keys, cfg)
	// 至少应有一次 info/error 调用
	if atomic.LoadInt32(&infoCount)+atomic.LoadInt32(&errCount) == 0 {
		t.Error("expected at least one logger callback")
	}
}

// TestEmptyResult 验证 emptyResult 字段
func TestEmptyResult(t *testing.T) {
	r := emptyResult(dataset.DBKey{Keyword: "x"})
	if r.Keyword != "x" {
		t.Errorf("expected keyword x, got %q", r.Keyword)
	}
	if r.Result || r.Filtered {
		t.Error("expected result/filtered to be false")
	}
	_ = report.TestResult{}
}
