// Package matchers implements the Pact matching DSL: matchers such as
// Like, EachLike and Term/Regex that generate example values while
// asserting on their type or shape rather than an exact literal, plus the
// struct-tag driven Match/MatchV2 helpers.
package matchers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/pact-foundation/pact-go/v2/models"
)

// matcherKindType is the pact:matcher:type value for the pact specification's
// generic "type" matcher (match by type/shape, not exact value). Shared
// across matcher.go and matcher_v3.go, wherever a matcher's contract-visible
// kind is "type".
const matcherKindType = "type"

// defaultFloatExample is the fallback example value match() generates for a
// float-typed field with no explicit example.
const defaultFloatExample = 1.1

// Term Matcher regexes.
const (
	hexadecimal = `[0-9a-fA-F]+`
	ipAddress   = `(\d{1,3}\.)+\d{1,3}`
	ipv6Address = `(\A([0-9a-f]{1,4}:){1,1}(:[0-9a-f]{1,4}){1,6}\Z)|(\A([0-9a-f]{1,4}:){1,2}(:[0-9a-f]{1,4}){1,5}\Z)|(\A([0-9a-f]{1,4}:){1,3}(:[0-9a-f]{1,4}){1,4}\Z)|(\A([0-9a-f]{1,4}:){1,4}(:[0-9a-f]{1,4}){1,3}\Z)|(\A([0-9a-f]{1,4}:){1,5}(:[0-9a-f]{1,4}){1,2}\Z)|(\A([0-9a-f]{1,4}:){1,6}(:[0-9a-f]{1,4}){1,1}\Z)|(\A(([0-9a-f]{1,4}:){1,7}|:):\Z)|(\A:(:[0-9a-f]{1,4}){1,7}\Z)|(\A((([0-9a-f]{1,4}:){6})(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3})\Z)|(\A(([0-9a-f]{1,4}:){5}[0-9a-f]{1,4}:(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3})\Z)|(\A([0-9a-f]{1,4}:){5}:[0-9a-f]{1,4}:(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3}\Z)|(\A([0-9a-f]{1,4}:){1,1}(:[0-9a-f]{1,4}){1,4}:(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3}\Z)|(\A([0-9a-f]{1,4}:){1,2}(:[0-9a-f]{1,4}){1,3}:(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3}\Z)|(\A([0-9a-f]{1,4}:){1,3}(:[0-9a-f]{1,4}){1,2}:(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3}\Z)|(\A([0-9a-f]{1,4}:){1,4}(:[0-9a-f]{1,4}){1,1}:(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3}\Z)|(\A(([0-9a-f]{1,4}:){1,5}|:):(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3}\Z)|(\A:(:[0-9a-f]{1,4}){1,5}:(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3}\Z)`
	uuid        = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`
	timestamp   = `^([\+-]?\d{4}(?!\d{2}\b))((-?)((0[1-9]|1[0-2])(\3([12]\d|0[1-9]|3[01]))?|W([0-4]\d|5[0-2])(-?[1-7])?|(00[1-9]|0[1-9]\d|[12]\d{2}|3([0-5]\d|6[1-6])))([T\s]((([01]\d|2[0-3])((:?)[0-5]\d)?|24\:?00)([\.,]\d+(?!:))?)?(\17[0-5]\d([\.,]\d+)?)?([zZ]|([\+-])([01]\d|2[0-3]):?([0-5]\d)?)?)?)?$`
	date        = `^([\+-]?\d{4}(?!\d{2}\b))((-?)((0[1-9]|1[0-2])(\3([12]\d|0[1-9]|3[01]))?|W([0-4]\d|5[0-2])(-?[1-7])?|(00[1-9]|0[1-9]\d|[12]\d{2}|3([0-5]\d|6[1-6])))?)`
	timeRegex   = `^(T\d\d:\d\d(:\d\d)?(\.\d+)?(([+-]\d\d:\d\d)|Z)?)?$`
)

var timeExample = time.Date(2000, 2, 1, 12, 30, 0, 0, time.UTC)

type eachLike struct {
	Value any `json:"value"`
	Min   int `json:"min"`
}

func (m eachLike) GetValue() any {
	return m.Value
}

// Fields and tags here must mirror eachLike by hand, keeping pact:matcher:type
// first: the key order is contract-visible in pact files another party consumes.
func (m eachLike) MarshalJSON() ([]byte, error) {
	//nolint:wrapcheck // encoding/json wraps a MarshalJSON failure in a
	// *json.MarshalerError recording the type and the original error, so an extra
	// prefix here would be doubled up in the message the caller finally sees.
	return json.Marshal(struct {
		Type  string `json:"pact:matcher:type"`
		Value any    `json:"value"`
		Min   int    `json:"min"`
	}{matcherKindType, m.Value, m.Min})
}

func (m eachLike) isMatcher() {
}

type like struct {
	Specification models.SpecificationVersion `json:"specification"`
	Type          string                      `json:"pact:matcher:type"`
	Value         any                         `json:"value"`
}

func (m like) GetValue() any {
	return m.Value
}

func (m like) isMatcher() {
}

type term struct {
	Value string `json:"value"`
	Type  string `json:"pact:matcher:type"`
	Regex string `json:"regex"` // TODO: should this be a golang regex?!
}

func (m term) GetValue() any {
	return m.Value
}

// Fields and tags here must mirror term by hand, keeping pact:matcher:type
// first: the key order is contract-visible in pact files another party consumes.
func (m term) MarshalJSON() ([]byte, error) {
	//nolint:wrapcheck // encoding/json wraps a MarshalJSON failure in a
	// *json.MarshalerError recording the type and the original error, so an extra
	// prefix here would be doubled up in the message the caller finally sees.
	return json.Marshal(struct {
		Type  string `json:"pact:matcher:type"`
		Value string `json:"value"`
		Regex string `json:"regex"`
	}{"regex", m.Value, m.Regex})
}

func (m term) isMatcher() {
}

// EachLike specifies that a given element in a JSON body can be repeated
// "minRequired" times. Number needs to be 1 or greater.
func EachLike(content any, minRequired int) Matcher {
	if minRequired < 1 {
		log.Println("[WARN] min value to an array matcher can't be less than one")
		minRequired = 1
	}
	examples := make([]any, minRequired)
	for i := range minRequired {
		examples[i] = content
	}
	return eachLike{
		Value: examples,
		Min:   minRequired,
	}
}

// ArrayMinLike is an alias for EachLike.
var ArrayMinLike = EachLike

// Like specifies that the given content type should be matched based
// on type (int, string etc.) instead of a verbatim match.
func Like(content any) Matcher {
	return like{
		Specification: models.V2,
		Type:          matcherKindType,
		Value:         content,
	}
}

// Term specifies that the matching should generate a value
// and also match using a regular expression.
func Term(generate string, matcher string) Matcher {
	return term{
		Value: generate,
		Regex: matcher,
	}
}

// HexValue defines a matcher that accepts hexadecimal values.
func HexValue() Matcher {
	return Regex("3F", hexadecimal)
}

// exampleIdentifier is the example integer value generated by Identifier().
const exampleIdentifier = 42

// Identifier defines a matcher that accepts integer values.
func Identifier() Matcher {
	return Like(exampleIdentifier)
}

// IPAddress defines a matcher that accepts valid IPv4 addresses.
func IPAddress() Matcher {
	return Regex("127.0.0.1", ipAddress)
}

// IPv4Address matches valid IPv4 addresses.
var IPv4Address = IPAddress

// IPv6Address defines a matcher that accepts IP addresses.
func IPv6Address() Matcher {
	return Regex("::ffff:192.0.2.128", ipAddress)
}

// Timestamp matches a pattern corresponding to the ISO_DATETIME_FORMAT, which
// is "yyyy-MM-dd'T'HH:mm:ss". The current date and time is used as the eaxmple.
func Timestamp() Matcher {
	return Regex(timeExample.Format(time.RFC3339), timestamp)
}

// Date matches a pattern corresponding to the ISO_DATE_FORMAT, which
// is "yyyy-MM-dd". The current date is used as the eaxmple.
func Date() Matcher {
	return Regex(timeExample.Format("2006-01-02"), date)
}

// Time matches a pattern corresponding to the ISO_DATE_FORMAT, which
// is "'T'HH:mm:ss". The current tem is used as the eaxmple.
func Time() Matcher {
	return Regex(timeExample.Format("T15:04:05"), timeRegex)
}

// UUID defines a matcher that accepts UUIDs. Produces a v4 UUID as the example.
func UUID() Matcher {
	return Regex("fc763eba-0905-41c5-a27f-3934ab26786c", uuid)
}

// Regex is a more appropriately named alias for the "Term" matcher.
var Regex = Term

// Matcher allows various implementations such String or StructMatcher
// to be provided in when matching with the DSL
// We use the strategy outlined at http://www.jerf.org/iri/post/2917
// to create a "sum" or "union" type.
type Matcher interface {
	// isMatcher is how we tell the compiler that strings
	// and other types are the same / allowed
	isMatcher()

	// GetValue returns the raw generated value for the matcher
	// without any of the matching detail context
	GetValue() any
}

// S is the string primitive wrapper (alias) for the Matcher type,
// it allows plain strings to be matched
// To keep backwards compatible with previous versions
// we aren't using an alias here.
type S string

// GetValue returns the raw generated value for the matcher
// without any of the matching detail context.
func (s S) GetValue() any {
	return s
}

// MarshalJSON encodes s as a plain JSON string, without matcher metadata.
func (s S) MarshalJSON() ([]byte, error) {
	//nolint:wrapcheck // encoding/json wraps a MarshalJSON failure in a
	// *json.MarshalerError recording the type and the original error, so an extra
	// prefix here would be doubled up in the message the caller finally sees.
	return json.Marshal(s.string())
}

func (s S) isMatcher() {}

func (s S) string() string {
	return string(s)
}

// String is the longer named form of the string primitive wrapper,
// it allows plain strings to be matched.
type String string

// GetValue returns the raw generated value for the matcher
// without any of the matching detail context.
func (s String) GetValue() any {
	return s
}

// MarshalJSON encodes s as a plain JSON string, without matcher metadata.
func (s String) MarshalJSON() ([]byte, error) {
	//nolint:wrapcheck // encoding/json wraps a MarshalJSON failure in a
	// *json.MarshalerError recording the type and the original error, so an extra
	// prefix here would be doubled up in the message the caller finally sees.
	return json.Marshal(s.string())
}

func (s String) isMatcher() {}

func (s String) string() string {
	return string(s)
}

// StructMatcher matches a complex object structure, which may itself
// contain nested Matchers.
type StructMatcher map[string]any

// GetValue returns the raw generated value for the matcher
// without any of the matching detail context.
func (m StructMatcher) GetValue() any {
	values := make(map[string]any, len(m))
	for k, v := range m {
		for {
			matcher, ok := v.(Matcher)
			if !ok {
				break
			}
			v = matcher.GetValue()
		}
		values[k] = v
	}
	return values
}

func (m StructMatcher) isMatcher() {}

type (
	// MapMatcher allows a map[string]string-like object
	// to also contain complex matchers.
	MapMatcher map[string]Matcher
	// Map has the same underlying type as MapMatcher, but is a distinct
	// defined type: converting between the two requires an explicit
	// conversion (e.g. Map(m) or MapMatcher(m)).
	Map MapMatcher
)

// UnmarshalJSON is a custom JSON parser for MapMatcher
// It treats the matchers as strings.
func (m *MapMatcher) UnmarshalJSON(bytes []byte) error {
	sk := make(map[string]string)
	err := json.Unmarshal(bytes, &sk)
	if err != nil {
		//nolint:wrapcheck // the inner Unmarshal into map[string]string already
		// fails with an error naming the offset - a *json.SyntaxError, or a
		// *json.UnmarshalTypeError that names the target type too - which is
		// everything a prefix could add.
		return err
	}

	*m = make(map[string]Matcher)
	for k, v := range sk {
		(*m)[k] = String(v)
	}

	return nil
}

type (
	// HeadersMatcher matches HTTP headers, keyed by header name, where
	// each value may itself be a matcher.
	HeadersMatcher = map[string][]Matcher
	// MetadataMatcher matches message metadata, keyed by metadata name.
	MetadataMatcher = MapMatcher
)

// QueryMatcher matches a query string interface
// type QueryMatcher map[string][]interface{} // Why was it an interface and not the same as the others?
// Can only be string values anyway, or.
type QueryMatcher map[string][]Matcher

// Takes an object and converts it to a JSON representation.
func objectToString(obj any) string {
	switch content := obj.(type) {
	case string:
		return content
	default:
		jsonString, err := json.Marshal(obj)
		if err != nil {
			log.Println("[DEBUG] objectToString: error unmarshaling object into string:", err.Error())
			return ""
		}
		return string(jsonString)
	}
}

// MatchV2 recursively traverses the provided type and outputs a
// matcher string for it that is compatible with the Pact dsl.
// By default, it requires slices to have a minimum of 1 element.
// For concrete types, it uses `dsl.Like` to assert that types match.
// Optionally, you may override these defaults by supplying custom
// pact tags on your structs.
//
// Supported Tag Formats
// Minimum Slice Size: `pact:"min=2"`
// String RegEx:       `pact:"example=2000-01-01,regex=^\\d{4}-\\d{2}-\\d{2}$"`.
func MatchV2(src any) Matcher {
	return match(reflect.TypeOf(src), getDefaults())
}

// match recursively traverses the provided type and outputs a
// matcher string for it that is compatible with the Pact dsl.
func match(srcType reflect.Type, params params) Matcher {
	switch srcType.Kind() {
	case reflect.Pointer:
		return match(srcType.Elem(), params)
	case reflect.Slice, reflect.Array:
		return EachLike(match(srcType.Elem(), getDefaults()), params.slice.min)
	case reflect.Struct:
		result := StructMatcher{}

		for field := range srcType.Fields() {
			result[strings.Split(field.Tag.Get("json"), ",")[0]] = match(field.Type, pluckParams(field.Type, field.Tag.Get("pact")))
		}
		return result
	case reflect.String:
		if params.str.regEx != "" {
			return Term(params.str.example, params.str.regEx)
		}
		if params.str.example != "" {
			return Like(params.str.example)
		}

		return Like("string")
	case reflect.Bool:
		if params.boolean.defined {
			return Like(params.boolean.value)
		}
		return Like(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if params.number.defined {
			return Like(params.number.integer)
		}
		return Like(1)
	case reflect.Float32, reflect.Float64:
		if params.number.defined {
			return Like(params.number.float)
		}
		return Like(defaultFloatExample)
	default:
		panic(fmt.Sprintf("match: unhandled type: %v", srcType))
	}
}

// params are plucked from 'pact' struct tags as match() traverses
// struct fields. They are passed back into match() along with their
// associated type to serve as parameters for the dsl functions.
type params struct {
	slice   sliceParams
	str     stringParams
	number  numberParams
	boolean boolParams
}

type numberParams struct {
	integer int
	float   float32
	defined bool
}
type boolParams struct {
	value   bool
	defined bool
}

type sliceParams struct {
	min int
}

type stringParams struct {
	example string
	regEx   string
}

// getDefaults returns the default params.
func getDefaults() params {
	return params{
		slice: sliceParams{
			min: 1,
		},
	}
}

// pluckParams converts a 'pact' tag into a pactParams struct
// Supported Tag Formats
// Minimum Slice Size: `pact:"min=2"`
// String RegEx:       `pact:"example=2000-01-01,regex=^\\d{4}-\\d{2}-\\d{2}$"`.
func pluckParams(srcType reflect.Type, pactTag string) params {
	params := getDefaults()
	if pactTag == "" {
		return params
	}

	switch kind := srcType.Kind(); kind {
	case reflect.Bool:
		_, err := fmt.Sscanf(pactTag, "example=%t", &params.boolean.value)
		if err != nil {
			triggerInvalidPactTagPanic(pactTag, err)
		}
		params.boolean.defined = true
	case reflect.Float32, reflect.Float64:
		_, err := fmt.Sscanf(pactTag, "example=%g", &params.number.float)
		if err != nil {
			triggerInvalidPactTagPanic(pactTag, err)
		}
		params.number.defined = true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		_, err := fmt.Sscanf(pactTag, "example=%d", &params.number.integer)
		if err != nil {
			triggerInvalidPactTagPanic(pactTag, err)
		}
		params.number.defined = true
	case reflect.Slice:
		_, err := fmt.Sscanf(pactTag, "min=%d", &params.slice.min)
		if err != nil {
			triggerInvalidPactTagPanic(pactTag, err)
		}
	case reflect.String:
		fullRegex := regexp.MustCompile(`regex=(.*)$`)
		exampleRegex := regexp.MustCompile(`^example=(.*)`)

		if fullRegex.MatchString(pactTag) {
			components := strings.Split(pactTag, ",regex=")

			if len(components[1]) == 0 {
				triggerInvalidPactTagPanic(pactTag, errors.New("invalid format: regex must not be empty"))
			}

			_, err := fmt.Sscanf(components[0], "example=%s", &params.str.example)
			if err != nil {
				triggerInvalidPactTagPanic(pactTag, err)
			}
			params.str.regEx = components[1]
		} else if exampleRegex.MatchString(pactTag) {
			components := strings.Split(pactTag, "example=")

			if len(components) != 2 || strings.TrimSpace(components[1]) == "" {
				triggerInvalidPactTagPanic(pactTag, errors.New("invalid format: example must not be empty"))
			}

			params.str.example = components[1]
		}
	default:
		// Other kinds (e.g. Struct, Pointer, Map) have no `pact:"..."` tag
		// support; the tag is silently ignored and the defaults are used.
	}

	return params
}

func triggerInvalidPactTagPanic(tag string, err error) {
	panic(fmt.Sprintf("match: encountered invalid pact tag %q . . . parsing failed with error: %v", tag, err))
}
