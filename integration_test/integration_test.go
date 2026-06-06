//go:build integration
// +build integration

// Package integration_test 提供了 sqlichecker 的端到端集成测试。
//
// 运行方式：
//
//	go test -tags=integration -v ./integration_test/...
//
// 测试行为：
//  1. 检查 127.0.0.1:5000 上是否已有服务端在运行（用户手动启动的 Python 或 Go 服务端）
//  2. 若没有则尝试自动启动 cmd/sqliserver/ 下的 Go 服务端
//  3. 依次对四种注入类型执行测试
//  4. 验证 select/from/where 三个关键字被识别为已过滤，
//     其它 7 个关键字被识别为未过滤
package integration_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"sqlifilter/internal/runner"
	"sqlifilter/utils/dataset"
	"sqlifilter/utils/fileio"

	"github.com/go-resty/resty/v2"
)

// 默认服务端地址（与 request_*.txt 中的 Host 头保持一致）
const (
	defaultServerURL   = "http://127.0.0.1:5000"
	serverHealthPath   = "/filtered_boolean_based?id=1"
	serverStartTimeout = 30 * time.Second
	testKeywordCount   = 10
)

var (
	repoRoot    string
	serverCmd   *exec.Cmd
	serverOwned bool // 是否由本测试启动了服务端（决定退出时是否 kill）

	// 10 个测试关键字：服务端会过滤 select/from/where，其它 7 个不过滤
	testKeywords = []dataset.DBKey{
		{Keyword: "select"},
		{Keyword: "from"},
		{Keyword: "where"},
		{Keyword: "union"},
		{Keyword: "insert"},
		{Keyword: "update"},
		{Keyword: "delete"},
		{Keyword: "drop"},
		{Keyword: "alter"},
		{Keyword: "create"},
	}

	// 每个关键字的期望过滤状态
	expectedFiltered = map[string]bool{
		"select": true, "from": true, "where": true,
		"union": false, "insert": false, "update": false,
		"delete": false, "drop": false, "alter": false, "create": false,
	}
)

// TestMain 是 Go 测试框架的全局入口，负责启动/关闭服务端并运行所有测试。
func TestMain(m *testing.M) {
	_, b, _, _ := runtime.Caller(0)
	b = filepath.FromSlash(b)
	repoRoot = filepath.Dir(b)
	// 上溯一级：integration_test -> 项目根目录
	parent := filepath.Dir(repoRoot)
	if parent != repoRoot {
		repoRoot = parent
	}

	// 探测已运行的服务端；若不存在则尝试自动启动
	if !isServerRunning() {
		fmt.Println("[integration] no server on 5000, starting sqliserver ...")
		if err := startServer(); err != nil {
			fmt.Fprintf(os.Stderr, "[integration] failed to start server: %v\n", err)
			fmt.Fprintln(os.Stderr, "[integration] please start a server manually on port 5000 and re-run")
			os.Exit(1)
		}
		serverOwned = true
	} else {
		fmt.Println("[integration] using existing server on 5000")
	}

	code := m.Run()
	if serverOwned {
		stopServer()
	}
	os.Exit(code)
}

// isServerRunning 探测 127.0.0.1:5000 上是否已有可用的服务端
func isServerRunning() bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(defaultServerURL + serverHealthPath)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// startServer 编译并启动 cmd/sqliserver 下的 Go 服务端
func startServer() error {
	serverDir := filepath.Join(repoRoot, "cmd", "sqliserver")

	// 先编译出可执行文件，避免每次 go run 拉取依赖造成延迟
	exeName := "sqlichecker-server"
	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}

	build := exec.Command("go", "build", "-o", exeName, ".")
	build.Dir = serverDir
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("build server: %w", err)
	}

	serverCmd = exec.Command(filepath.Join(serverDir, exeName))
	serverCmd.Stdout = os.Stdout
	serverCmd.Stderr = os.Stderr
	if err := serverCmd.Start(); err != nil {
		return fmt.Errorf("start server: %w", err)
	}

	// 轮询等待服务端就绪
	deadline := time.Now().Add(serverStartTimeout)
	for time.Now().Before(deadline) {
		if isServerRunning() {
			fmt.Println("[integration] server is ready")
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("server did not become ready within %s", serverStartTimeout)
}

// stopServer 关闭由本测试启动的服务端
func stopServer() {
	if serverCmd == nil || serverCmd.Process == nil {
		return
	}
	_ = serverCmd.Process.Kill()
	_, _ = serverCmd.Process.Wait()
}

// runTest 加载指定请求文件，并对 10 个关键字运行测试，验证每个关键字的过滤结果。
// reqFile 请求文件名（位于 sqlifilter demo 目录）
// expr    检测表达式
// timeout 整体超时（时间盲注需要较长等待）
func runTest(t *testing.T, reqFile, expr string, timeout time.Duration) {
	t.Helper()

	reqPath := filepath.Join(repoRoot, "demo", reqFile)
	reqContent, err := fileio.ReadFile(reqPath)
	if err != nil {
		t.Fatalf("read request file %s: %v", reqFile, err)
	}

	httpClient := resty.New()
	httpClient.SetTimeout(30 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	results := runner.Run(ctx, httpClient, testKeywords, runner.Config{
		Workers:    3,
		Retries:    0,
		RequestTpl: reqContent,
		ExprStr:    expr,
		SSL:        false,
		Debug:      true,
	})

	if len(results) != testKeywordCount {
		t.Fatalf("expected %d results, got %d", testKeywordCount, len(results))
	}

	failures := 0
	for i, r := range results {
		kw := testKeywords[i].Keyword
		want := expectedFiltered[kw]
		if r.Filtered != want {
			t.Errorf("keyword=%-7s expected filtered=%-5v got filtered=%-5v (result=%v resp_time=%.2fs resp_len=%d)",
				kw, want, r.Filtered, r.Result, r.RespTime, r.RespLength)
			failures++
		} else {
			t.Logf("keyword=%-7s filtered=%-5v (ok)", kw, r.Filtered)
		}
	}
	if failures > 0 {
		t.FailNow()
	}
}

// TestBooleanInjection 验证布尔注入：服务端被过滤时不再返回 success
func TestBooleanInjection(t *testing.T) {
	runTest(t, "request_bool.txt", `resp_text contains "success"`, 2*time.Minute)
}

// TestErrorInjection 验证报错注入：服务端被过滤时错误信息中不包含关键字
func TestErrorInjection(t *testing.T) {
	runTest(t, "request_error.txt", `counts(resp_text, keyword) > 0`, 2*time.Minute)
}

// TestTimeInjection 验证时间注入。
// 实测响应时间（基于 cmd/sqliserver 当前实现）：
//   - 过滤后 (select/from/where)：IF 条件为 false，MySQL 不执行 SLEEP，
//     仅进入 Scan 失败分支 sleep(3)，总耗时约 3s
//   - 未过滤 (union/insert/...)：IF 条件为 true，MySQL 执行 SLEEP(3)，
//     加上 Scan 失败分支 sleep(3)，总耗时约 6s
//
// 使用 4.5s 作为分界，可稳妥区分两种情况。
func TestTimeInjection(t *testing.T) {
	runTest(t, "request_time.txt", `resp_time > 4.5`, 3*time.Minute)
}

// TestUnionInjection 验证联合注入。
// 当前 request_union.txt 含字面量 "SELECT"，被服务端一并过滤后 SQL 失效，
// 过滤前后均返回相同的 MySQL 错误，无法通过响应内容区分。
// 此用例保留以记录这一限制。
func TestUnionInjection(t *testing.T) {
	t.Skip("request_union.txt 含有字面量 SELECT，被服务端过滤后导致 UNION 子句语法不合法，" +
		"过滤前后的响应均为 MySQL 错误信息，无法通过内容区分")
}
