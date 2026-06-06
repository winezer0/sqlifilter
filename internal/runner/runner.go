// Package runner 提供测试执行与并发调度能力。
package runner

import (
	"context"
	"sqlifilter/internal/expr"
	"sync"
	"time"

	"sqlifilter/utils/dataset"
	"sqlifilter/utils/httpx"
	"sqlifilter/utils/report"

	"github.com/go-resty/resty/v2"
	"github.com/rs/zerolog/log"
	"golang.org/x/time/rate"
)

// Config 运行器配置
type Config struct {
	Workers     int
	Retries     int
	RetryAfter  time.Duration
	RateLimit   int          // 预留，0 表示不限速
	RequestTpl  string       // 原始请求模板（含占位符）
	ExprStr     string       // 检测表达式
	SSL         bool         // 是否走 HTTPS
	Debug       bool         // 调试模式（控制响应体是否输出）
	LoggerDebug func(string) // 可选：自定义 debug 输出函数，便于测试
	LoggerInfo  func(string) // 可选：自定义 info 输出函数
	LoggerError func(string) // 可选：自定义 error 输出函数
}

// Run 在指定并发数下执行所有关键字的测试，返回测试结果。
// 当 ctx 被取消时，尚未开始的任务会被放弃，正在执行的任务尽力终止。
func Run(ctx context.Context, client *resty.Client, dbKeys []dataset.DBKey, cfg Config) []report.TestResult {
	results := make([]report.TestResult, len(dbKeys))
	if len(dbKeys) == 0 {
		return results
	}

	workers := cfg.Workers
	if workers < 1 {
		workers = 1
	}

	// 限速：0 表示不限速；构造一个 burst 等于 workers 的限速器
	var limiter *rate.Limiter
	if cfg.RateLimit > 0 {
		limiter = rate.NewLimiter(rate.Limit(cfg.RateLimit), cfg.RateLimit)
	}

	type job struct {
		key   dataset.DBKey
		index int
	}
	jobs := make(chan job, len(dbKeys))
	var wg sync.WaitGroup

	// 启动 worker
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := range jobs {
				if ctx.Err() != nil {
					// 已取消，用零值填充
					results[j.index] = emptyResult(j.key)
					continue
				}
				// 限速等待
				if limiter != nil {
					if err := limiter.Wait(ctx); err != nil {
						results[j.index] = emptyResult(j.key)
						continue
					}
				}
				results[j.index] = processOne(ctx, client, cfg, j.key)
			}
		}(w)
	}

	// 分发任务
	go func() {
		defer close(jobs)
		for i, key := range dbKeys {
			select {
			case <-ctx.Done():
				return
			case jobs <- job{key: key, index: i}:
			}
		}
	}()

	wg.Wait()
	return results
}

// processOne 处理单个关键字的测试
func processOne(ctx context.Context, client *resty.Client, cfg Config, key dataset.DBKey) report.TestResult {
	logInfo(cfg.LoggerInfo, "Testing keyword", key.Keyword)

	replaced := httpx.ReplacePlaceholders(cfg.RequestTpl, key.Keyword)

	resp, err := httpx.SendRequestWithRetry(ctx, client, replaced, cfg.SSL, cfg.Retries, cfg.RetryAfter)
	if err != nil {
		logError(cfg.LoggerError, "Request failed", key.Keyword, err)
		return report.TestResult{
			Keyword:    key.Keyword,
			KeyLength:  len(key.Keyword),
			Result:     false,
			Filtered:   false,
			RespTime:   resp.Time,
			RespLength: 0,
			Timestamp:  time.Now().Format(time.RFC3339),
		}
	}

	// 响应体仅在 debug 模式输出，避免淹没日志
	if cfg.Debug {
		logDebug(cfg.LoggerDebug, "Server response", key.Keyword, resp.Body)
	}

	vars := map[string]interface{}{
		"keyword":   key.Keyword,
		"keylength": len(key.Keyword),
		"resp_text": resp.Body,
		"resp_time": resp.Time,
	}

	result, evalErr := expr.Evaluate(cfg.ExprStr, vars)
	if evalErr != nil {
		logError(cfg.LoggerError, "Expression evaluation failed", key.Keyword, evalErr)
		return report.TestResult{
			Keyword:    key.Keyword,
			KeyLength:  len(key.Keyword),
			Result:     false,
			Filtered:   false,
			RespTime:   resp.Time,
			RespLength: len(resp.Body),
			Timestamp:  time.Now().Format(time.RFC3339),
		}
	}

	boolResult, _ := result.(bool)
	if boolResult {
		logInfo(cfg.LoggerInfo, "Keyword not filtered", key.Keyword)
	} else {
		logInfo(cfg.LoggerInfo, "Keyword filtered", key.Keyword)
	}

	return report.TestResult{
		Keyword:    key.Keyword,
		KeyLength:  len(key.Keyword),
		Result:     boolResult,
		Filtered:   !boolResult,
		RespTime:   resp.Time,
		RespLength: len(resp.Body),
		Timestamp:  time.Now().Format(time.RFC3339),
	}
}

// emptyResult 在 ctx 取消时填充的占位结果
func emptyResult(key dataset.DBKey) report.TestResult {
	return report.TestResult{
		Keyword:    key.Keyword,
		KeyLength:  len(key.Keyword),
		Result:     false,
		Filtered:   false,
		RespTime:   0,
		RespLength: 0,
		Timestamp:  time.Now().Format(time.RFC3339),
	}
}

// logInfo/info 优先使用注入的回调，否则使用 zerolog 全局 logger
func logInfo(fn func(string), msg, keyword string) {
	if fn != nil {
		fn(keyword)
		return
	}
	log.Info().Str("keyword", keyword).Msg(msg)
}

func logDebug(fn func(string), msg, keyword, body string) {
	if fn != nil {
		fn(body)
		return
	}
	log.Debug().Str("keyword", keyword).Str("response", body).Msg(msg)
}

func logError(fn func(string), msg, keyword string, err error) {
	if fn != nil {
		fn(err.Error())
		return
	}
	log.Error().Err(err).Str("keyword", keyword).Msg(msg)
}
