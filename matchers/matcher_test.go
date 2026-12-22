package matchers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"reflect"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMatcher_TermString(t *testing.T) {
	expected := formatJSON(`
		{
			"pact:matcher:type": "regex",
			"value": "myawesomeword",
			"regex": "\\w+"
		}`)

	match := formatJSON(Term("myawesomeword", `\w+`))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_TermGetValue(t *testing.T) {
	expected := "myawesomeword"
	match := Term("myawesomeword", `\w+`).GetValue()

	if expected != match {
		t.Fatalf("Expected Term Value to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_TermInvalidRegex(t *testing.T) {
	require.Panics(t, func() {
		_ = Term("test", `(`)
	}, "Term should panic when provided with an invalid regex")
}

func TestMatcher_TermMismatch(t *testing.T) {
    require.Panics(t, func() {
        _ = Term("notanumber", `\d+`)
    }, "Term should panic when example value does not match regex")
}

func TestMatcher_LikeBasicString(t *testing.T) {
	expected := formatJSON(`
		{
			"specification": "2.0.0",
		  "pact:matcher:type": "type",
		  "value": "myspecialvalue"
		}`)

	match := formatJSON(Like("myspecialvalue"))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_LikeAsObject(t *testing.T) {
	expected := formatJSON(`
		{
			"specification": "2.0.0",
		  "pact:matcher:type": "type",
		  "value": {"baz":"bat"}
		}`)

	match := formatJSON(Like(map[string]string{
		"baz": "bat",
	}))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_LikeNumber(t *testing.T) {
	expected := formatJSON(`
		{
			"specification": "2.0.0",
		  "pact:matcher:type": "type",
		  "value": 42
		}`)

	match := formatJSON(Like(42))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_LikeNumberAsString(t *testing.T) {
	expected := formatJSON(`
		{
		  "specification": "2.0.0",
		  "pact:matcher:type": "type",
		  "value": "42"
		}`)

	match := formatJSON(Like("42"))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_LikeGetValue(t *testing.T) {
	expected := "myspecialvalue"
	match := Like("myspecialvalue").GetValue()

	if expected != match {
		t.Fatalf("Expected Like Value to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_EachLikeNumber(t *testing.T) {
	expected := formatJSON(`
		{
		  "pact:matcher:type": "type",
		  "value": [42],
		  "min": 1
		}`)

	match := formatJSON(EachLike(42, 1))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_EachLikeNumberAsString(t *testing.T) {
	expected := formatJSON(`
		{
		  "pact:matcher:type": "type",
		  "value": ["42"],
		  "min": 1
		}`)

	match := formatJSON(EachLike("42", 1))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_EachLikeString(t *testing.T) {
	expected := formatJSON(`
		{
		  "pact:matcher:type": "type",
		  "value": ["someword"],
		  "min": 1
		}`)

	match := formatJSON(EachLike("someword", 1))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_EachLikeObject(t *testing.T) {
	expected := formatJSON(`
		{
			"pact:matcher:type": "type",
			"value": [
				{
					"somekey": "someval"
				},
				{
					"somekey": "someval"
				},
				{
					"somekey": "someval"
				}
			],
			"min": 3
		}`)

	match := formatJSON(EachLike(map[string]string{
		"somekey": "someval",
	}, 3))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_EachLikeArray(t *testing.T) {
	expected := formatJSON(`
		{
		  "pact:matcher:type": "type",
		  "value": [1],
		  "min": 1
		}`)

	match := formatJSON(EachLike(1, 1))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_EachLikeGetValue(t *testing.T) {
	expected := []any{"42"}
	match := EachLike("42", 1).GetValue()

	assert.Equal(t, expected, match)
}

func TestMatcher_StructMatcherGetValue(t *testing.T) {
	expected := map[string]any{
		"name":      "build #3455",
		"timestamp": "2017-09-17T19:43:12+03:00",
		"plain":     true,
	}
	match := StructMatcher{
		"name":      Like("build #3455"),
		"timestamp": Term("2017-09-17T19:43:12+03:00", `\d+-\d+-\d+T\d+:\d+:\d+.+`),
		"plain":     true,
	}.GetValue()

	assert.Equal(t, expected, match)
}

func TestMatcher_StructMatcherGetValueNested(t *testing.T) {
	expected := map[string]any{
		"user": map[string]any{
			"id":       123,
			"username": "firstlast",
		},
	}
	match := StructMatcher{
		"user": Like(StructMatcher{
			"id":       Like(123),
			"username": Term("firstlast", `[a-zA-Z]+`),
		}),
	}.GetValue()

	assert.Equal(t, expected, match)
}

func TestMatcher_NestLikeInEachLike(t *testing.T) {
	expected := formatJSON(`
		{
			"pact:matcher:type": "type",
			"value": [
				{
					"id": {
						"specification": "2.0.0",
						"pact:matcher:type": "type",
						"value": 10
					}
				}
			],
			"min": 1
		}`)

	match := formatJSON(EachLike(StructMatcher{
		"id": Like(10),
	}, 1))

	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_NestTermInEachLike(t *testing.T) {
	expected := formatJSON(`
	{
		"pact:matcher:type": "type",
		"value": [
			{
				"colour": {
					"pact:matcher:type": "regex",
					"value": "red",
					"regex": "red|green"
				}
			}
		],
		"min": 1
	}`)

	match := formatJSON(
		EachLike(
			StructMatcher{
				"colour": Term("red", "red|green"),
			},
			1))

	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_NestedEachLike(t *testing.T) {
	expected := formatJSON(`
		{
			"pact:matcher:type": "type",
			"value": [
				{
					"pact:matcher:type": "type",
					"value": [
						"blue"
					],
					"min": 1
				}
			],
			"min": 1
		}`)

	match := formatJSON(
		EachLike(
			EachLike("blue", 1),
			1))

	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

func TestMatcher_NestAllTheThings(t *testing.T) {
	expected := formatJSON(`{
		"pact:matcher:type": "type",
		"value": [
			{
				"pact:matcher:type": "type",
				"value": [
					{
						"colour": {
							"pact:matcher:type": "regex",
							"value": "red",
							"regex": "red|green|blue"
						},
						"size": {
							"specification": "2.0.0",
							"pact:matcher:type": "type",
							"value": 10
						},
						"tag": {
							"pact:matcher:type": "type",
							"value": [
								[
									{
										"specification": "2.0.0",
										"pact:matcher:type": "type",
										"value": "jumper"
									},
									{
										"specification": "2.0.0",
										"pact:matcher:type": "type",
										"value": "shirt"
									}
								],
								[
									{
										"specification": "2.0.0",
										"pact:matcher:type": "type",
										"value": "jumper"
									},
									{
										"specification": "2.0.0",
										"pact:matcher:type": "type",
										"value": "shirt"
									}
								]
							],
							"min": 2
						}
					}
				],
				"min": 1
			}
		],
		"min": 1
	}`)

	match := formatJSON(
		EachLike(
			EachLike(
				StructMatcher{
					"colour": Term("red", "red|green|blue"),
					"size":   Like(10),
					"tag":    EachLike([]Matcher{Like("jumper"), Like("shirt")}, 2),
				},
				1),
			1))
	if expected != match {
		t.Fatalf("Expected Term to match. '%s' != '%s'", expected, match)
	}
}

// Format a JSON document to make comparison easier.
func formatJSON(object any) any {
	var out bytes.Buffer
	switch content := object.(type) {
	case string:
		_ = json.Indent(&out, []byte(content), "", "\t")
	default:
		jsonString, err := json.Marshal(object)
		if err != nil {
			log.Println("[ERROR] unable to marshal json:", err)
		}
		_ = json.Indent(&out, jsonString, "", "\t")
	}

	return out.String()
}

// Instrument the StructMatcher type to be able to assert the
// values and regexs contained within!
func getMatcherValue(m any) any {
	mString := objectToString(m)

	// try like
	likeValue := &like{}
	err := json.Unmarshal([]byte(mString), likeValue)
	if err == nil && likeValue.Value != nil {
		return likeValue.Value
	}

	// try term
	termValue := &term{}
	err = json.Unmarshal([]byte(mString), termValue)
	if err == nil && termValue != nil {
		return termValue.Value
	}

	return "no value found"
}

func TestMatcher_SugarMatchers(t *testing.T) {
	type matcherTestCase struct {
		matcher  Matcher
		testCase func(val any) error
	}
	matchers := map[string]matcherTestCase{
		"HexValue": {
			matcher: HexValue(),
			testCase: func(v any) error {
				s, valid := v.(string)
				if !valid || s != "3F" {
					return fmt.Errorf("want '3F', got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"Identifier": {
			matcher: Identifier(),
			testCase: func(v any) error {
				_, valid := v.(float64) // JSON converts numbers to float64 in anonymous structs
				if !valid {
					return fmt.Errorf("want int, got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"Integer": {
			matcher: Integer(1),
			testCase: func(v any) error {
				_, valid := v.(float64) // JSON converts numbers to float64 in anonymous structs
				if !valid {
					return fmt.Errorf("want int, got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"IPAddress": {
			matcher: IPAddress(),
			testCase: func(v any) error {
				s, valid := v.(string)
				if !valid || s != "127.0.0.1" {
					return fmt.Errorf("want '127.0.0.1', got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"IPv4Address": {
			matcher: IPv4Address(),
			testCase: func(v any) error {
				s, valid := v.(string)
				if !valid || s != "127.0.0.1" {
					return fmt.Errorf("want '127.0.0.1', got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"IPv6Address": {
			matcher: IPv6Address(),
			testCase: func(v any) error {
				s, valid := v.(string)
				if !valid || s != "::ffff:192.0.2.128" {
					return fmt.Errorf("want '::ffff:192.0.2.128', got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"Decimal": {
			matcher: Decimal(27.3),
			testCase: func(v any) error {
				_, valid := v.(float64)
				if !valid {
					return fmt.Errorf("want float64, got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"Timestamp": {
			matcher: Timestamp(),
			testCase: func(v any) error {
				_, valid := v.(string)
				if !valid {
					return fmt.Errorf("want string, got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"Date": {
			matcher: Date(),
			testCase: func(v any) error {
				_, valid := v.(string)
				if !valid {
					return fmt.Errorf("want string, got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"Time": {
			matcher: Time(),
			testCase: func(v any) error {
				_, valid := v.(string)
				if !valid {
					return fmt.Errorf("want string, got '%v'", reflect.TypeOf(v))
				}
				return nil
			},
		},
		"UUID": {
			matcher: UUID(),
			testCase: func(v any) error {
				s, valid := v.(string)
				if !valid {
					return fmt.Errorf("want string, got '%v'", reflect.TypeOf(v))
				}

				match, err := regexp.MatchString(uuid, s)
				if err != nil {
					return fmt.Errorf("matching %q against the uuid pattern: %w", s, err)
				}
				if !match {
					return fmt.Errorf("want string, got '%v'", v)
				}
				return nil
			},
		},
	}
	var err error
	for k, v := range matchers {
		err = v.testCase(getMatcherValue(v.matcher))
		if err != nil {
			t.Fatalf("error validating matcher '%s': %v", k, err)
		}
	}
}

func ExampleLike_string() {
	match := Like("myspecialvalue")
	fmt.Println(formatJSON(match))
	// Output:
	//{
	//	"specification": "2.0.0",
	//	"pact:matcher:type": "type",
	//	"value": "myspecialvalue"
	//}
}

func ExampleLike_object() {
	match := Like(map[string]string{"baz": "bat"})
	fmt.Println(formatJSON(match))
	// Output:
	//{
	//	"specification": "2.0.0",
	//	"pact:matcher:type": "type",
	//	"value": {
	//		"baz": "bat"
	//	}
	//}
}

func ExampleLike_number() {
	match := Like(42)
	fmt.Println(formatJSON(match))
	// Output:
	//{
	//	"specification": "2.0.0",
	//	"pact:matcher:type": "type",
	//	"value": 42
	//}
}

func ExampleTerm() {
	match := Term("myawesomeword", `\w+`)
	fmt.Println(formatJSON(match))
	// Output:
	// {
	// 	"pact:matcher:type": "regex",
	// 	"value": "myawesomeword",
	// 	"regex": "\\w+"
	// }
}

func ExampleEachLike() {
	match := EachLike(1, 3)
	fmt.Println(formatJSON(match))
	// Output:
	//{
	//	"pact:matcher:type": "type",
	//	"value": [
	//		1,
	//		1,
	//		1
	//	],
	//	"min": 3
	//}
}

func TestMatch(t *testing.T) {
	type jsonStruct struct {
		ValueWithOmitEmpty string `json:"value,omitempty"`
	}
	type wordDTO struct {
		Word   string `json:"word"`
		Length int    `json:"length"`
	}
	type dateDTO struct {
		Date string `json:"date" pact:"example=2000-01-01,regex=^\\d{4}-\\d{2}-\\d{2}$"`
	}
	type wordsDTO struct {
		Words []string `json:"words" pact:"min=2"`
	}
	type boolDTO struct {
		Boolean bool `json:"boolean" pact:"example=true"`
	}
	type numberDTO struct {
		Integer int     `json:"integer" pact:"example=42"`
		Float   float32 `json:"float"   pact:"example=6.66"`
	}
	type zeroNumberDTO struct {
		Integer int     `json:"integer" pact:"example=0"`
		Float   float64 `json:"float"   pact:"example=0"`
	}
	str := "str"
	type args struct {
		src any
	}
	tests := []struct {
		name      string
		args      args
		want      Matcher
		wantPanic bool
	}{
		{
			name: "recursive case - ptr",
			args: args{
				src: &str,
			},
			want: Like("string"),
		},
		{
			name: "recursive case - slice",
			args: args{
				src: []string{},
			},
			want: EachLike(Like("string"), 1),
		},
		{
			name: "recursive case - array",
			args: args{
				src: [1]string{},
			},
			want: EachLike(Like("string"), 1),
		},
		{
			name: "recursive case - struct",
			args: args{
				src: wordDTO{},
			},
			want: StructMatcher{
				"word":   Like("string"),
				"length": Like(1),
			},
		},
		{
			name: "recursive case - struct with json omitempty tags",
			args: args{
				src: jsonStruct{},
			},
			want: StructMatcher{
				"value": Like("string"),
			},
		},
		{
			name: "recursive case - struct with custom string tag",
			args: args{
				src: dateDTO{},
			},
			want: StructMatcher{
				"date": Term("2000-01-01", `^\d{4}-\d{2}-\d{2}$`),
			},
		},
		{
			name: "recursive case - struct with custom slice tag",
			args: args{
				src: wordsDTO{},
			},
			want: StructMatcher{
				"words": EachLike(Like("string"), 2),
			},
		},
		{
			name: "recursive case - struct with bool",
			args: args{
				src: boolDTO{},
			},
			want: StructMatcher{
				"boolean": Like(true),
			},
		},
		{
			name: "recursive case - struct with int and float",
			args: args{
				src: numberDTO{},
			},
			want: StructMatcher{
				"integer": Like(42),
				"float":   Like(float32(6.66)),
			},
		},
		{
			name: "recursive case - struct with zero int and float examples",
			args: args{
				src: zeroNumberDTO{},
			},
			want: StructMatcher{
				"integer": Like(0),
				"float":   Like(float32(0)),
			},
		},
		{
			name: "base case - string",
			args: args{
				src: "string",
			},
			want: Like("string"),
		},
		{
			name: "base case - bool",
			args: args{
				src: true,
			},
			want: Like(true),
		},
		{
			name: "base case - int",
			args: args{
				src: 1,
			},
			want: Like(1),
		},
		{
			name: "base case - int8",
			args: args{
				src: int8(1),
			},
			want: Like(1),
		},
		{
			name: "base case - int16",
			args: args{
				src: int16(1),
			},
			want: Like(1),
		},
		{
			name: "base case - int32",
			args: args{
				src: int32(1),
			},
			want: Like(1),
		},
		{
			name: "base case - int64",
			args: args{
				src: int64(1),
			},
			want: Like(1),
		},
		{
			name: "base case - uint",
			args: args{
				src: uint(1),
			},
			want: Like(1),
		},
		{
			name: "base case - uint8",
			args: args{
				src: uint8(1),
			},
			want: Like(1),
		},
		{
			name: "base case - uint16",
			args: args{
				src: uint16(1),
			},
			want: Like(1),
		},
		{
			name: "base case - uint32",
			args: args{
				src: uint32(1),
			},
			want: Like(1),
		},
		{
			name: "base case - uint64",
			args: args{
				src: uint64(1),
			},
			want: Like(1),
		},
		{
			name: "base case - float32",
			args: args{
				src: float32(1),
			},
			want: Like(1.1),
		},
		{
			name: "base case - float64",
			args: args{
				src: float64(1),
			},
			want: Like(1.1),
		},
		{
			name: "error - unhandled type",
			args: args{
				src: make(map[string]string),
			},
			wantPanic: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Matcher
			var didPanic bool
			defer func() {
				if rec := recover(); rec != nil {
					fmt.Println(rec)
					didPanic = true
				}
				if tt.wantPanic != didPanic {
					t.Errorf("Match() - '%s': didPanic = %v, want %v", tt.name, didPanic, tt.wantPanic)
				} else if !didPanic && !reflect.DeepEqual(got, tt.want) {
					t.Errorf("Match() - '%s':  = %v, want %v", tt.name, got, tt.want)
				}
			}()

			got = MatchV2(tt.args.src)
			log.Println("Got matcher: ", got)
		})
	}
}

func Test_pluckParams(t *testing.T) {
	type args struct {
		srcType reflect.Type
		pactTag string
	}
	tests := []struct {
		name      string
		args      args
		want      params
		wantPanic bool
	}{
		{
			name: "expected use - slice tag",
			args: args{
				srcType: reflect.TypeFor[[]string](),
				pactTag: "min=2",
			},
			want: params{
				slice: sliceParams{
					min: 2,
				},
				str: stringParams{
					example: getDefaults().str.example,
					regEx:   getDefaults().str.regEx,
				},
			},
		},
		{
			name: "empty slice tag",
			args: args{
				srcType: reflect.TypeFor[[]string](),
				pactTag: "",
			},
			want: getDefaults(),
		},
		{
			name: "invalid slice tag - no min",
			args: args{
				srcType: reflect.TypeFor[[]string](),
				pactTag: "min=",
			},
			wantPanic: true,
		},
		{
			name: "invalid slice tag - min typo capital letter",
			args: args{
				srcType: reflect.TypeFor[[]string](),
				pactTag: "Min=2",
			},
			wantPanic: true,
		},
		{
			name: "invalid slice tag - min typo non-number",
			args: args{
				srcType: reflect.TypeFor[[]string](),
				pactTag: "min=a",
			},
			wantPanic: true,
		},
		{
			name: "expected use - string tag",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "example=aBcD123,regex=[A-Za-z0-9]",
			},
			want: params{
				slice: sliceParams{
					min: getDefaults().slice.min,
				},
				str: stringParams{
					example: "aBcD123",
					regEx:   "[A-Za-z0-9]",
				},
			},
		},
		{
			name: "expected use - string tag with backslash",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "example=33,regex=\\d{2}",
			},
			want: params{
				slice: sliceParams{
					min: getDefaults().slice.min,
				},
				str: stringParams{
					example: "33",
					regEx:   `\d{2}`,
				},
			},
		},
		{
			name: "expected use - string tag with complex string",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "example=Jean-Marie de La Beaujardière😀😍",
			},
			want: params{
				slice: sliceParams{
					min: getDefaults().slice.min,
				},
				str: stringParams{
					example: "Jean-Marie de La Beaujardière😀😍",
				},
			},
		},
		{
			name: "expected use - example with no regex",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "example=aBcD123",
			},
			want: params{
				slice: sliceParams{
					min: getDefaults().slice.min,
				},
				str: stringParams{
					example: "aBcD123",
				},
			},
			wantPanic: false,
		},
		{
			name: "empty string tag",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "",
			},
			want: getDefaults(),
		},
		{
			name: "invalid string tag - no example value",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "example=,regex=[A-Za-z0-9]",
			},
			wantPanic: true,
		},
		{
			name: "invalid string tag - no example",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "regex=[A-Za-z0-9]",
			},
			wantPanic: true,
		},
		{
			name: "invalid string tag - empty example",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "example=",
			},
			wantPanic: true,
		},
		{
			name: "invalid string tag - example typo",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "exmple=aBcD123,regex=[A-Za-z0-9]",
			},
			wantPanic: true,
		},
		{
			name: "invalid string tag - no regex value",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "example=aBcD123,regex=",
			},
			wantPanic: true,
		},
		{
			name: "invalid string tag - space inserted",
			args: args{
				srcType: reflect.TypeFor[string](),
				pactTag: "example=aBcD123 regex=[A-Za-z0-9]",
			},
			wantPanic: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got params
			var didPanic bool
			defer func() {
				if rec := recover(); rec != nil {
					didPanic = true
				}
				if tt.wantPanic != didPanic {
					t.Errorf("pluckParams() didPanic = %v, want %v", didPanic, tt.wantPanic)
				} else if !didPanic && !reflect.DeepEqual(got, tt.want) {
					t.Errorf("pluckParams() = %v, want %v", got, tt.want)
				}
			}()
			got = pluckParams(tt.args.srcType, tt.args.pactTag)
		})
	}
}
