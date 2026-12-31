package conf

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	p "github.com/Oudwins/zog/pkgs/internals"
	zconst "github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestDefaultIssueFormatter(t *testing.T) {
	tests := []struct {
		input *p.ZogIssue
		want  string
	}{
		{input: &p.ZogIssue{Code: zconst.IssueCodeRequired, Dtype: zconst.TypeString}, want: DefaultErrMsgMap[zconst.TypeString][zconst.IssueCodeRequired]},
		{input: &p.ZogIssue{Code: zconst.IssueCodeRequired, Dtype: zconst.TypeString, Message: "DON'T OVERRIDE ME"}, want: "DON'T OVERRIDE ME"},
		{input: &p.ZogIssue{Code: "INVALID_ERR_CODE", Dtype: zconst.TypeString}, want: "string is invalid"},
	}

	for _, test := range tests {
		IssueFormatter(test.input, nil)
		assert.Equal(t, test.want, test.input.Message)
	}
}

func formatTemplate(tmpl string, params map[string]any, value any) string {
	e := p.ZogIssue{Code: "code", Dtype: "type", Params: params, Value: value}
	NewDefaultFormatter(zconst.LangMap{"type": {"code": tmpl}})(&e, nil)
	return e.Message
}

func TestDefaultFormatterPlaceholders(t *testing.T) {
	params := map[string]any{"min": 3, "max": 5, "empty": "", "": "no name", "with space": "spaced"}
	long := strings.Repeat("long text ", 50)
	tests := []struct {
		name   string
		tmpl   string
		params map[string]any
		want   string
	}{
		{"empty template", "", params, ""},
		{"no placeholder", "is invalid", params, "is invalid"},
		{"one", "at least {{min}} items", params, "at least 3 items"},
		{"only a placeholder", "{{min}}", params, "3"},
		{"several", "{{min}} to {{max}}", params, "3 to 5"},
		{"adjacent", "{{min}}{{max}}", params, "35"},
		{"repeated", "{{min}}, {{max}}, {{min}}", params, "3, 5, 3"},
		{"empty param", "a{{empty}}b", params, "ab"},
		{"empty name", "a {{}}", params, "a no name"},
		{"name with a space", "{{with space}}", params, "spaced"},
		{"non ascii", "文字列は {{min}} 文字以上", params, "文字列は 3 文字以上"},
		{"longer than the buffer", long + "{{min}} " + long, params, long + "3 " + long},

		{"value", "got {{value}}", params, "got 42"},
		{"value without params", "got {{value}}", nil, "got 42"},
		{"value param wins", "got {{value}}", map[string]any{"value": "param"}, "got param"},
		{"nil value param wins", "got {{value}}", map[string]any{"value": nil}, "got <nil>"},

		{"unknown", "{{unknown}} {{min}}", params, "{{unknown}} 3"},
		{"unknown without params", "{{min}}", nil, "{{min}}"},
		{"names are exact", "{{ min }} {{Min}}", params, "{{ min }} {{Min}}"},

		{"single braces", "{min} {{min}}", params, "{min} 3"},
		{"never closed", "{{min}} {{max", params, "3 {{max"},
		{"half closed", "{{min} {{max}}", params, "{{min} 5"},
		{"never opened", "min}} {{max}}", params, "min}} 5"},
		{"extra braces", "{{{min}}}", params, "{3}"},
		{"nested", "{{a {{min}} b}}", params, "{{a 3 b}}"},
		{"only braces", "{{{{ }}", params, "{{{{ }}"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, formatTemplate(test.tmpl, test.params, 42))
		})
	}
}

func TestDefaultFormatterDoesNotExpandReplacements(t *testing.T) {
	params := map[string]any{"a": "{{b}}", "b": "{{value}}", "open": "{{", "empty": ""}
	assert.Equal(t, "{{b}} {{value}} {{a}}", formatTemplate("{{a}} {{b}} {{value}}", params, "{{a}}"))
	assert.Equal(t, "{{a}}", formatTemplate("{{open}}a}}", params, nil))
	assert.Equal(t, "{{a}}", formatTemplate("{{{empty}}{a}}", params, nil))
}

type stringerParam int

func (s stringerParam) String() string { return "stringer" }

type namedString string

func TestDefaultFormatterMatchesSprintf(t *testing.T) {
	values := []any{
		"", "text", "ünï 日本", "\xff", namedString("named"),
		0, -7, math.MaxInt, math.MinInt, int8(-8), uint64(math.MaxUint64),
		0.0, math.Copysign(0, -1), 1.5, 3.0, 1e5, 1e6, 123456789.0, 1e20, 1e21, 1e-4, 1e-5, math.MaxFloat64, math.SmallestNonzeroFloat64,
		math.Inf(1), math.Inf(-1), math.NaN(), float32(0.1),
		[]string(nil), []string{}, []string{""}, []string{"a"}, []string{"a", "", "c d"}, []namedString{"a", "b"}, []int{1, 2}, []any{"a", 1, nil},
		nil, true, map[string]int{"b": 1, "a": 2}, struct{ A int }{1}, new(string),
		time.Date(2024, 1, 2, 3, 4, 5, 6, time.UTC), stringerParam(1), fmt.Errorf("an error"),
	}
	for _, v := range values {
		want := fmt.Sprintf("<%v>", v)
		assert.Equal(t, want, formatTemplate("<{{param}}>", map[string]any{"param": v}, nil), "param %T", v)
		assert.Equal(t, want, formatTemplate("<{{value}}>", nil, v), "value %T", v)
	}
}

func TestDefaultFormatterUsesLangMapChanges(t *testing.T) {
	m := zconst.LangMap{"type": {"code": "old {{min}}"}}
	formatter := NewDefaultFormatter(m)
	format := func() string {
		e := p.ZogIssue{Code: "code", Dtype: "type", Params: map[string]any{"min": 1}}
		formatter(&e, nil)
		return e.Message
	}
	assert.Equal(t, "old 1", format())
	m["type"]["code"] = "new {{min}}"
	assert.Equal(t, "new 1", format())
	m["type"] = map[zconst.ZogIssueCode]string{"code": "replaced {{min}}"}
	assert.Equal(t, "replaced 1", format())
}
