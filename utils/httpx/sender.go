package httpx

import (
	"context"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// Response represents the result of a single HTTP request.
type Response struct {
	Body string
	Time float64
}

// SendRequest 发送单个 HTTP 请求，返回响应体与耗时。
// ctx 用于支持取消（例如 Ctrl+C 触发时取消正在进行的请求）。
func SendRequest(ctx context.Context, client *resty.Client, reqContent string, ssl bool) (*Response, error) {
	parsed, err := ParseRequest(reqContent, ssl)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s://%s%s", parsed.Scheme, parsed.Host, EncodePath(parsed.Path))

	start := time.Now()
	request := client.R().
		SetContext(ctx).
		SetBody(parsed.Body)

	resp, err := request.Execute(parsed.Method, url)
	duration := time.Since(start).Seconds()

	if err != nil {
		return &Response{Body: "", Time: duration}, fmt.Errorf("request failed: %w", err)
	}

	return &Response{Body: string(resp.Body()), Time: duration}, nil
}

// SendRequestWithRetry 在网络错误时按指定次数与间隔重试。
func SendRequestWithRetry(ctx context.Context, client *resty.Client, reqContent string, ssl bool, retries int, retryInterval time.Duration) (*Response, error) {
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(retryInterval):
			}
		}
		resp, err := SendRequest(ctx, client, reqContent, ssl)
		if err == nil {
			return resp, nil
		}
		lastErr = err
	}
	return &Response{Body: "", Time: 0}, fmt.Errorf("after %d retries: %w", retries, lastErr)
}
