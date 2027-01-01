package parse_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"go.rtnl.ai/confire/parse"
)

type benchDecoder struct{ value string }

func (d *benchDecoder) Decode(value string) error {
	d.value = value
	return nil
}

type benchSetter struct{ value string }

func (s *benchSetter) Set(value string) error {
	s.value = value
	return nil
}

type benchBinary struct{ value []byte }

func (u *benchBinary) UnmarshalBinary(data []byte) error {
	u.value = data
	return nil
}

func BenchmarkParse(b *testing.B) {
	benchmarks := []struct {
		name  string
		value string
		typ   reflect.Type
	}{
		{"string", "confire", reflect.TypeFor[string]()},
		{"bool", "true", reflect.TypeFor[bool]()},
		{"int", "-42", reflect.TypeFor[int]()},
		{"uint", "42", reflect.TypeFor[uint]()},
		{"float", "3.14", reflect.TypeFor[float64]()},
		{"duration", "1h30m", reflect.TypeFor[time.Duration]()},
		{"pointer", "42", reflect.TypeFor[*int]()},
		{"bytes", "Y29uZmlyZQ==", reflect.TypeFor[[]byte]()},
		{"strings", strings.Repeat("alpha,", 9) + "alpha", reflect.TypeFor[[]string]()},
		{"ints", strings.Repeat("42,", 9) + "42", reflect.TypeFor[[]int]()},
		{"map", "a:1,b:2,c:3,d:4,e:5", reflect.TypeFor[map[string]int]()},
		{"decoder", "confire", reflect.TypeFor[benchDecoder]()},
		{"setter", "confire", reflect.TypeFor[benchSetter]()},
		{"textUnmarshaler", "2027-01-01T00:00:00Z", reflect.TypeFor[time.Time]()},
		{"binaryUnmarshaler", "Y29uZmlyZQ==", reflect.TypeFor[benchBinary]()},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			// Bad map keys and values are currently dropped without an error, so also
			// check that something was parsed.
			field := reflect.New(bm.typ).Elem()
			if err := parse.Parse(bm.value, field); err != nil {
				b.Fatal(err)
			}
			if field.IsZero() {
				b.Fatalf("no value was parsed from %q", bm.value)
			}

			// Each iteration parses into a new value so that pointers are allocated.
			b.ReportAllocs()
			for b.Loop() {
				if err := parse.Parse(bm.value, reflect.New(bm.typ).Elem()); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
