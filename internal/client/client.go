// Package client 提供 HTTP 客户端构造（代理、SSL、超时、连接池）。
package client

import (
	"crypto/tls"
	"fmt"
	"net/url"
	"time"

	"github.com/go-resty/resty/v2"
)

// Config HTTP 客户端配置
type Config struct {
	Timeout    time.Duration
	Proxy      string        // 形如 "http://127.0.0.1:8080" 或 "socks5://127.0.0.1:1080"，空表示不代理
	VerifySSL  bool          // true 验证证书，false 跳过
	Retries    int           // 失败重试次数（业务层处理）
	RetryAfter time.Duration // 重试间隔
	RateLimit  int           // 每秒最大请求数（0 表示不限速）
}

// New 根据 Config 构造一个配置好的 *resty.Client。
// 当 VerifySSL 为 false 时，跳过证书校验，便于自签证书目标测试。
func New(cfg Config) (*resty.Client, error) {
	c := resty.New()
	c.SetTimeout(cfg.Timeout)

	if !cfg.VerifySSL {
		c.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
	}

	if cfg.Proxy != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err != nil {
			return nil, fmt.Errorf("invalid proxy URL %q: %w", cfg.Proxy, err)
		}
		c.SetProxy(proxyURL.String())
	}

	return c, nil
}
