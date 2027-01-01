package confire_test

import (
	"slices"
	"testing"
	"time"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/confire/defaults"
	"go.rtnl.ai/confire/env"
	"go.rtnl.ai/confire/validate"
)

// The benchmarks only use the public API so that they can be run unchanged to compare
// different implementations of confire. Run them with:
//
//	go test -run '^$' -bench . ./...

const benchPrefix = "bench"

// A small config with six values and no nesting.
type benchFlat struct {
	Name    string        `required:"true"`
	Port    int           `default:"8080"`
	Debug   bool          `default:"false"`
	Timeout time.Duration `default:"5s"`
	Rate    float64       `default:"1.0"`
	Peers   []string      `default:"alpha,bravo"`
}

var benchFlatEnv = map[string]string{
	"BENCH_NAME":  "confire",
	"BENCH_DEBUG": "true",
	"BENCH_PEERS": "charlie,delta",
}

// A config with an embedded struct, struct values, struct pointers, and Validate
// methods with both kinds of receivers.
type benchNested struct {
	BenchLogging
	Server struct {
		Addr string `default:":8080" required:"true"`
		TLS  benchTLS
	}
	Database *benchDatabase
	Auth     *benchAuth
}

type BenchLogging struct {
	Level string `default:"info"`
	JSON  bool   `default:"true"`
}

func (BenchLogging) Validate() error { return nil }

type benchTLS struct {
	Enabled  bool   `default:"false"`
	CertFile string `split_words:"true" default:"cert.pem"`
}

func (benchTLS) Validate() error { return nil }

type benchDatabase struct {
	URL      string `required:"true"`
	ReadOnly bool   `split_words:"true"`
	MaxConns int    `split_words:"true" default:"10"`
}

func (*benchDatabase) Validate() error { return nil }

type benchAuth struct {
	Audience string   `default:"http://localhost" required:"true"`
	Keys     []string `default:"a,b"`
}

func (*benchAuth) Validate() error { return nil }

var benchNestedEnv = map[string]string{
	"BENCH_LEVEL":                "debug",
	"BENCH_SERVER_ADDR":          ":9000",
	"BENCH_SERVER_TLS_CERT_FILE": "server.pem",
	"BENCH_DATABASE_URL":         "postgres://localhost:5432/db",
	"BENCH_DATABASE_MAX_CONNS":   "20",
	"BENCH_AUTH_KEYS":            "c,d",
}

// A config with forty fields of mixed types and no nesting.
type benchWide struct {
	Name1    string         `default:"confire" required:"true"`
	Port1    int            `default:"8080"`
	Enabled1 bool           `default:"true"`
	Timeout1 time.Duration  `default:"5s"`
	Rate1    float64        `default:"0.5"`
	Peers1   []string       `default:"alpha,bravo"`
	Limit1   uint32         `default:"100"`
	Labels1  map[string]int `default:"a:1,b:2"`
	Name2    string         `default:"confire" required:"true"`
	Port2    int            `default:"8080"`
	Enabled2 bool           `default:"true"`
	Timeout2 time.Duration  `default:"5s"`
	Rate2    float64        `default:"0.5"`
	Peers2   []string       `default:"alpha,bravo"`
	Limit2   uint32         `default:"100"`
	Labels2  map[string]int `default:"a:1,b:2"`
	Name3    string         `default:"confire" required:"true"`
	Port3    int            `default:"8080"`
	Enabled3 bool           `default:"true"`
	Timeout3 time.Duration  `default:"5s"`
	Rate3    float64        `default:"0.5"`
	Peers3   []string       `default:"alpha,bravo"`
	Limit3   uint32         `default:"100"`
	Labels3  map[string]int `default:"a:1,b:2"`
	Name4    string         `default:"confire" required:"true"`
	Port4    int            `default:"8080"`
	Enabled4 bool           `default:"true"`
	Timeout4 time.Duration  `default:"5s"`
	Rate4    float64        `default:"0.5"`
	Peers4   []string       `default:"alpha,bravo"`
	Limit4   uint32         `default:"100"`
	Labels4  map[string]int `default:"a:1,b:2"`
	Name5    string         `default:"confire" required:"true"`
	Port5    int            `default:"8080"`
	Enabled5 bool           `default:"true"`
	Timeout5 time.Duration  `default:"5s"`
	Rate5    float64        `default:"0.5"`
	Peers5   []string       `default:"alpha,bravo"`
	Limit5   uint32         `default:"100"`
	Labels5  map[string]int `default:"a:1,b:2"`
}

var benchWideEnv = map[string]string{
	"BENCH_PORT1":    "9000",
	"BENCH_TIMEOUT1": "30s",
	"BENCH_PEERS1":   "charlie,delta",
	"BENCH_LABELS1":  "c:3,d:4",
	"BENCH_PORT2":    "9000",
	"BENCH_TIMEOUT2": "30s",
	"BENCH_PEERS2":   "charlie,delta",
	"BENCH_LABELS2":  "c:3,d:4",
	"BENCH_PORT3":    "9000",
	"BENCH_TIMEOUT3": "30s",
	"BENCH_PEERS3":   "charlie,delta",
	"BENCH_LABELS3":  "c:3,d:4",
	"BENCH_PORT4":    "9000",
	"BENCH_TIMEOUT4": "30s",
	"BENCH_PEERS4":   "charlie,delta",
	"BENCH_LABELS4":  "c:3,d:4",
	"BENCH_PORT5":    "9000",
	"BENCH_TIMEOUT5": "30s",
	"BENCH_PEERS5":   "charlie,delta",
	"BENCH_LABELS5":  "c:3,d:4",
}

func BenchmarkProcess(b *testing.B) {
	benchmarkStructs(b, benchmarkProcess[benchFlat], benchmarkProcess[benchNested], benchmarkProcess[benchWide])
}

func BenchmarkDefaults(b *testing.B) {
	benchmarkStructs(b, benchmarkDefaults[benchFlat], benchmarkDefaults[benchNested], benchmarkDefaults[benchWide])
}

func BenchmarkEnv(b *testing.B) {
	benchmarkStructs(b, benchmarkEnv[benchFlat], benchmarkEnv[benchNested], benchmarkEnv[benchWide])
}

func BenchmarkValidate(b *testing.B) {
	benchmarkStructs(b, benchmarkValidate[benchFlat], benchmarkValidate[benchNested], benchmarkValidate[benchWide])
}

type benchmark func(b *testing.B, environ map[string]string)

// Runs a benchmark with each of the flat, nested, and wide structs.
func benchmarkStructs(b *testing.B, flat, nested, wide benchmark) {
	b.Run("flat", func(b *testing.B) { flat(b, benchFlatEnv) })
	b.Run("nested", func(b *testing.B) { nested(b, benchNestedEnv) })
	b.Run("wide", func(b *testing.B) { wide(b, benchWideEnv) })
}

// Each iteration starts with an empty struct, as Process modifies it.
func benchmarkProcess[T any](b *testing.B, environ map[string]string) {
	setBenchEnv[T](b, environ)
	b.ReportAllocs()
	for b.Loop() {
		var conf T
		if err := confire.Process(benchPrefix, &conf); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkDefaults[T any](b *testing.B, _ map[string]string) {
	b.ReportAllocs()
	for b.Loop() {
		var conf T
		if err := defaults.Process(&conf); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkEnv[T any](b *testing.B, environ map[string]string) {
	setBenchEnv[T](b, environ)
	b.ReportAllocs()
	for b.Loop() {
		var conf T
		if err := env.Process(benchPrefix, &conf); err != nil {
			b.Fatal(err)
		}
	}
}

// Validate is run on a config that has already been processed, so that it is valid.
func benchmarkValidate[T any](b *testing.B, environ map[string]string) {
	setBenchEnv[T](b, environ)

	var conf T
	if err := confire.Process(benchPrefix, &conf); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		if err := validate.Validate(&conf); err != nil {
			b.Fatal(err)
		}
	}
}

// Sets the environment for a benchmark, failing if a variable is not one that T reads,
// which would mean that the benchmark does less work than intended.
func setBenchEnv[T any](b *testing.B, environ map[string]string) {
	b.Helper()

	var conf T
	infos, err := env.Gather(benchPrefix, &conf)
	if err != nil {
		b.Fatal(err)
	}

	for key, value := range environ {
		if !slices.ContainsFunc(infos, func(info env.Info) bool { return info.Key == key }) {
			b.Fatalf("%s is not read by %T", key, conf)
		}
		b.Setenv(key, value)
	}
}
