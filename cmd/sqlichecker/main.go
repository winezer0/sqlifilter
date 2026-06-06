// sqlichecker 是 SQL 注入关键字过滤检测的客户端入口。
// 仅负责参数解析、启动编排；具体的执行、输出、HTTP 客户端均在
// internal 与 utils 子包中实现。
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sqlifilter/internal/expr"
	"syscall"
	"time"

	"sqlifilter/embeds"
	"sqlifilter/internal/client"
	"sqlifilter/internal/output"
	"sqlifilter/internal/runner"
	"sqlifilter/utils/dataset"
	"sqlifilter/utils/fileio"
	"sqlifilter/utils/httpx"

	"github.com/jessevdk/go-flags"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Options 命令行参数
type Options struct {
	ReqFile      string        `short:"r" long:"req" description:"HTTP request file path" required:"false"`
	SSL          bool          `short:"s" long:"ssl" description:"Use HTTPS protocol"`
	KeysFile     string        `short:"k" long:"keys" description:"Keywords CSV file path or database type (mysql/mssql/oracle/postgresql/sqlite)"`
	ExprStr      string        `short:"e" long:"expr" description:"Check expression (vars: keyword, keylength, resp_text, resp_time; funcs: contains, in, length, counts)"`
	OutputFormat string        `short:"f" long:"format" choice:"csv" choice:"json" default:"csv" description:"Output format (csv/json)"`
	OutputFile   string        `short:"o" long:"output" description:"Output file path, default uses URL normalized filename with timestamp"`
	GenDBKeys    bool          `long:"gen" description:"Generate embedded dbkeys files to dbkeys directory"`
	Proxy        string        `short:"p" long:"proxy" description:"Proxy URL (http:// or socks5://), empty to disable"`
	VerifySSL    bool          `long:"verify-ssl" description:"Verify SSL certificate (default: skip)"`
	Workers      int           `short:"w" long:"workers" default:"1" description:"Number of concurrent workers"`
	Timeout      time.Duration `long:"timeout" default:"10s" description:"Per-request timeout"`
	Retries      int           `long:"retries" default:"0" description:"Retry times on network failure"`
	RetryAfter   time.Duration `long:"retry-interval" default:"500ms" description:"Interval between retries"`
	RateLimit    int           `long:"rate" default:"0" description:"Max requests per second (0: unlimited)"`
	Debug        bool          `short:"d" long:"debug" description:"Enable debug mode (print full response body)"`
}

// main 入口：参数解析 -> 启动编排
func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// run 是真正的入口，返回 error 便于测试。
// main 拆分为若干个职责单一的步骤。
func run() error {
	opts, err := parseOptions()
	if err != nil {
		return err
	}

	initLogger(opts.Debug)
	log.Info().Msg("sqlichecker started")

	// 处理 --gen
	if opts.GenDBKeys {
		return runGen()
	}

	// 校验必填参数
	if err := validateRequired(opts); err != nil {
		return err
	}

	// 校验表达式语法
	if err := expr.ValidateExpression(opts.ExprStr, expr.DefaultVars()); err != nil {
		return err
	}
	log.Info().Msg("Expression validation passed")

	// 启动期构建可取消 context
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// 加载请求模板
	reqContent, err := fileio.ReadFile(opts.ReqFile)
	if err != nil {
		return fmt.Errorf("read request file: %w", err)
	}

	// 加载关键字
	keysLoader := dataset.NewLoader("")
	dbKeys, err := keysLoader.Load(opts.KeysFile)
	if err != nil {
		return fmt.Errorf("load keywords: %w", err)
	}
	if len(dbKeys) == 0 {
		return errors.New("keywords file is empty")
	}
	log.Info().Int("total", len(dbKeys)).Msg("Loaded keywords")

	// 构造 HTTP 客户端
	httpClient, err := client.New(client.Config{
		Timeout:   opts.Timeout,
		Proxy:     opts.Proxy,
		VerifySSL: opts.VerifySSL,
	})
	if err != nil {
		return fmt.Errorf("build http client: %w", err)
	}
	if opts.Proxy != "" {
		log.Info().Str("proxy", opts.Proxy).Msg("Using proxy")
	}
	log.Info().
		Int("workers", opts.Workers).
		Int("retries", opts.Retries).
		Dur("timeout", opts.Timeout).
		Msg("Starting test")

	// 并发执行
	results := runner.Run(ctx, httpClient, dbKeys, runner.Config{
		Workers:    opts.Workers,
		Retries:    opts.Retries,
		RetryAfter: opts.RetryAfter,
		RateLimit:  opts.RateLimit,
		RequestTpl: reqContent,
		ExprStr:    opts.ExprStr,
		SSL:        opts.SSL,
		Debug:      opts.Debug,
	})

	// 输出
	outPath, err := output.Save(output.Options{
		OutputFile: opts.OutputFile,
		Format:     opts.OutputFormat,
		ReqContent: reqContent,
		SSL:        opts.SSL,
		DefaultName: func(rc string, ssl bool) string {
			return httpx.BuildOutputFilename(rc, ssl)
		},
		ResultDir: "result",
	}, results)
	if err != nil {
		return fmt.Errorf("save results: %w", err)
	}
	log.Info().Str("file", outPath).Msg("Test results saved")
	return nil
}

// parseOptions 解析命令行参数，并对 --help 单独处理
func parseOptions() (*Options, error) {
	var opts Options
	// HelpFlag 启用 --help，关闭 PrintErrors 避免自动打印重复内容
	parser := flags.NewParser(&opts, flags.HelpFlag|flags.PassDoubleDash)
	if _, err := parser.Parse(); err != nil {
		// *flags.Error 的 Type 字段标识具体的错误类型
		if e, ok := err.(*flags.Error); ok && e.Type == flags.ErrHelp {
			parser.WriteHelp(os.Stdout)
			os.Exit(0)
		}
		return nil, err
	}
	return &opts, nil
}

// initLogger 初始化 zerolog，控制台输出到 stderr
func initLogger(debug bool) {
	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	if debug {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}
	log.Logger = zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339}).
		With().Timestamp().Logger()
}

// validateRequired 校验 -r/-k/-e 必填
func validateRequired(opts *Options) error {
	if opts.ReqFile == "" {
		return errors.New("missing required flag: -r/--req")
	}
	if opts.KeysFile == "" {
		return errors.New("missing required flag: -k/--keys")
	}
	if opts.ExprStr == "" {
		return errors.New("missing required flag: -e/--expr")
	}
	return nil
}

// runGen 处理 --gen，将内嵌文件释放到 dbkeys 目录
func runGen() error {
	targetDir := filepath.Join(filepath.Dir(os.Args[0]), "dbkeys")
	log.Info().Str("targetDir", targetDir).Msg("Generating embedded dbkeys files")
	if err := embeds.GenerateDBKeysFiles(targetDir); err != nil {
		return fmt.Errorf("generate files: %w", err)
	}
	log.Info().Msg("All embedded files generated successfully")
	return nil
}
