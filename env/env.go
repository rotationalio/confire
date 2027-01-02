/*
Package env is a port of the github.com/kelseyhightower/envconfig package that is
modified for use in confire's multi-config system. This package decodes environment
variables based on a user defined specification in order to configure a struct from the
environment with required or default values.
*/
package env

import (
	"fmt"
	"iter"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"go.rtnl.ai/confire/errors"
	"go.rtnl.ai/confire/internal/structs"
	"go.rtnl.ai/confire/internal/walk"
	"go.rtnl.ai/confire/parse"
)

const (
	tagIgnored    = "ignored"
	tagSplitWords = "split_words"
	tagEnvConfig  = "envconfig"
	tagEnv        = "env"
)

// Process populates the specified struct based on environment variables.
func Process(prefix string, spec interface{}) error {
	infos, err := Gather(prefix, spec)

	for _, info := range infos {
		// Try to find the environment variable
		value, ok := os.LookupEnv(info.Key)
		if !ok && info.Alt != "" {
			value, ok = os.LookupEnv(info.Alt)
		}

		// If we didn't find an environment variable, skip the field
		if !ok {
			continue
		}

		// Process the field from the environment
		if err = parse.ParseField(value, info.Field); err != nil {
			target := &errors.ParseError{}
			if errors.As(err, &target) {
				target.Source = info.Key
				return target
			}
			return err
		}
	}

	return err
}

// MustProcess is the same as Process but panics if an error occurs
func MustProcess(prefix string, spec interface{}) {
	if err := Process(prefix, spec); err != nil {
		panic(err)
	}
}

type Info struct {
	Name  string         // Name of the field to compute the envvar from
	Alt   string         // String specified by the env tag
	Key   string         // The final environment variable key determined by the algorithm
	Field *structs.Field // The actual field to set the envvar from (along with tags)
}

var gatherRegexp = regexp.MustCompile("([^A-Z]+|[A-Z]+[^A-Z]+|[A-Z]+)")
var acronymRegexp = regexp.MustCompile("([A-Z]+)([A-Z][^A-Z]+)")

// Gather returns the information needed to set each field of spec, which must be a
// pointer to a struct, from the environment. The fields of a nested struct are listed
// in place of the struct unless it can decode itself, and ignored fields are left out.
//
// Nil pointers to structs are allocated, so that values can be set through Info.Field.
// A struct type that contains a pointer to itself is not supported and returns
// errors.ErrRecursiveType.
func Gather(prefix string, spec any) (infos []Info, err error) {
	var s *structs.Struct
	if s, err = structs.New(spec); err != nil || !s.IsPointer() {
		return nil, errors.ErrInvalidSpecification
	}

	return gather(prefix, walk.Fields(spec), make([]Info, 0, s.NumField()))
}

// gather appends the information of the fields and of the fields of nested structs to
// infos, using the prefix for the keys of the fields.
func gather(prefix string, fields iter.Seq2[*walk.Item, error], infos []Info) (_ []Info, err error) {
	for item, werr := range fields {
		if werr != nil {
			return nil, werr
		}

		// Skip any ignored fields, without allocating them.
		field := item.Field
		if isTrue(field.Tag(tagIgnored)) {
			continue
		}

		if err = item.Attach(); err != nil {
			return nil, err
		}

		// Capture information about the config variable
		info := Info{
			Name:  field.Name(),
			Alt:   strings.ToUpper(oneOf(field.Tag(tagEnv), field.Tag(tagEnvConfig))),
			Field: field,
		}

		// Default to the field name as the envvar name (will be upcased)
		info.Key = info.Name

		// Best effort to un-pick camel casing as separate words
		if isTrue(field.Tag(tagSplitWords)) {
			words := gatherRegexp.FindAllStringSubmatch(field.Name(), -1)
			if len(words) > 0 {
				var name []string
				for _, words := range words {
					if m := acronymRegexp.FindStringSubmatch(words[0]); len(m) == 3 {
						name = append(name, m[1], m[2])
					} else {
						name = append(name, words[0])
					}
				}
				info.Key = strings.Join(name, "_")
			}
		}

		if info.Alt != "" {
			info.Key = info.Alt
		}

		if prefix != "" {
			info.Key = fmt.Sprintf("%s_%s", prefix, info.Key)
		}

		info.Key = strings.ToUpper(info.Key)

		// The fields of a nested struct replace it, unless it can decode itself.
		if field.Kind() == reflect.Struct && !parse.IsDecodable(field) {
			innerPrefix := prefix
			if !item.IsEmbedded() {
				innerPrefix = info.Key
			}

			if infos, err = gather(innerPrefix, item.Fields(), infos); err != nil {
				return nil, err
			}
			continue
		}

		infos = append(infos, info)
	}

	return infos, nil
}

func isTrue(s string) bool {
	// Most tags are not set, and parsing an empty string allocates an error.
	if s == "" {
		return false
	}

	b, _ := strconv.ParseBool(s)
	return b
}

func oneOf(strs ...string) string {
	for _, s := range strs {
		if s != "" {
			return s
		}
	}
	return ""
}
