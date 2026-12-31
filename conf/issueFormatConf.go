package conf

// Default error messages for all schemas. Replace the text with your own messages to customize the error messages for all zog schemas
// As a general rule of thumb, if an error message only has one parameter, the parameter name will be the same as the error code
import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Oudwins/zog/i18n/en"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

// Deprecated: Use DefaultIssueMsgMap instead
// Default error messages for all schemas. Replace the text with your own messages to customize the error messages for all zog schemas
// As a general rule of thumb, if an error message only has one parameter, the parameter name will be the same as the error code
var DefaultErrMsgMap zconst.LangMap = en.Map

// Default error messages for all schemas. Replace the text with your own messages to customize the error messages for all zog schemas
// As a general rule of thumb, if an error message only has one parameter, the parameter name will be the same as the error code
var DefaultIssueMessageMap zconst.LangMap = en.Map

func NewDefaultFormatter(m zconst.LangMap) p.IssueFmtFunc {
	return func(e *p.ZogIssue, c p.Ctx) {
		if e.Message != "" {
			return
		}
		// Check if the error msg is defined do nothing if it set
		t := e.Dtype
		msg, ok := m[t][e.Code]
		if !ok {
			e.SetMessage(m[t][zconst.IssueCodeFallback])
			return
		}
		e.SetMessage(renderMessage(msg, e))
	}

}

// Replaces every {{param}} in the template with that param of the issue. {{value}} is the issue's value unless there is a param with that name.
// Placeholders without a param stay as they are. The text that replaces a placeholder is never treated as a template.
func renderMessage(tmpl string, e *p.ZogIssue) string {
	start := strings.Index(tmpl, "{{")
	if start == -1 {
		return tmpl
	}
	// Most messages fit, so the only allocation is the final string
	buf := make([]byte, 0, 128)
	for start != -1 {
		name, rest, closed := strings.Cut(tmpl[start+2:], "}}")
		if !closed {
			break
		}
		val, ok := e.Params[name]
		if !ok && name == "value" {
			val, ok = e.Value, true
		}
		if ok {
			buf = append(buf, tmpl[:start]...)
			buf = appendValue(buf, val)
			tmpl = rest
		} else {
			// Skip a single brace so that the {{min}} in {{{min}}} is still found
			buf = append(buf, tmpl[:start+1]...)
			tmpl = tmpl[start+1:]
		}
		start = strings.Index(tmpl, "{{")
	}
	buf = append(buf, tmpl...)
	return string(buf)
}

// Appends val formatted like fmt's %v, without the cost of fmt for the most common param types
func appendValue(buf []byte, val any) []byte {
	switch v := val.(type) {
	case string:
		return append(buf, v...)
	case int:
		return strconv.AppendInt(buf, int64(v), 10)
	case float64:
		return strconv.AppendFloat(buf, v, 'g', -1, 64)
	case []string:
		buf = append(buf, '[')
		for i, s := range v {
			if i > 0 {
				buf = append(buf, ' ')
			}
			buf = append(buf, s...)
		}
		return append(buf, ']')
	default:
		return fmt.Append(buf, v)
	}
}

// Default Issue Message formatter it uses the errors above. Please override the `IssueFormatter` variable instead of this one to customize the error messages for all zog schemas
var DefaultIssueFormatter p.IssueFmtFunc = NewDefaultFormatter(DefaultIssueMessageMap)

// Override this. This is the function use across all Zog schemas to format issue messages
/*
Usage:
```go
conf.IssueFormatter = func(e p.ZogIssue, c z.Ctx) {
     switch e.Code() {
     case zconst.IssueCodeCustom:
          e.SetMessage("Custom message")
	 default:
		conf.DefaultIssueFormatter(e, c) // fallback to default formatter
     }
}
```
*/
var IssueFormatter = DefaultIssueFormatter
