package usage_test

import (
	"fmt"
	"io"
	"reflect"
	"testing"
	"time"

	"go.rtnl.ai/confire/usage"
)

type benchFlat struct {
	Name    string        `required:"true" desc:"the name of the service"`
	Port    int           `default:"8080" desc:"the port to listen on"`
	Debug   bool          `default:"false"`
	Timeout time.Duration `default:"5s" desc:"read timeout"`
	Rate    float64       `default:"1.0"`
	Peers   []string      `default:"alpha,bravo"`
}

type benchNested struct {
	Level  string `default:"info"`
	Server struct {
		Addr string `default:":8080" required:"true" desc:"the address to bind to"`
		TLS  *benchTLS
	}
	Database *benchDatabase
}

type benchTLS struct {
	Enabled  bool   `default:"false"`
	CertFile string `split_words:"true"`
}

type benchDatabase struct {
	URL      string `required:"true" desc:"the database to connect to"`
	MaxConns int    `split_words:"true" default:"10"`
}

// Returns a struct type with forty fields of mixed types and no nesting.
func benchWide() reflect.Type {
	flat := reflect.TypeFor[benchFlat]()
	fields := make([]reflect.StructField, 40)
	for i := range fields {
		fields[i] = flat.Field(i % flat.NumField())
		fields[i].Name = fmt.Sprintf("%s%d", fields[i].Name, i)
		fields[i].Offset, fields[i].Index = 0, nil
	}
	return reflect.StructOf(fields)
}

func BenchmarkUsagef(b *testing.B) {
	benchmarks := []struct {
		name string
		typ  reflect.Type
	}{
		{"flat", reflect.TypeFor[benchFlat]()},
		{"nested", reflect.TypeFor[benchNested]()},
		{"wide", benchWide()},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			// Each iteration starts with an empty struct, as nil pointers are allocated.
			b.ReportAllocs()
			for b.Loop() {
				spec := reflect.New(bm.typ).Interface()
				if err := usage.Usagef("bench", spec, io.Discard, usage.DefaultTableFormat); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
