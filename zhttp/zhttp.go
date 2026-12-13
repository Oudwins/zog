package zhttp

import (
	"errors"
	"iter"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	"github.com/Oudwins/zog"
	"github.com/Oudwins/zog/conf"
	"github.com/Oudwins/zog/parsers/zjson"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

type ParserFunc = func(r *http.Request) (p.DataProvider, *p.ZogIssue)

var (
	formTag    string = "form"
	queryParam string = "query"
)

var Config = struct {
	Parsers struct {
		JSON          ParserFunc
		Form          ParserFunc
		Query         ParserFunc
		MultipartForm ParserFunc
	}
}{
	Parsers: struct {
		JSON          ParserFunc
		Form          ParserFunc
		Query         ParserFunc
		MultipartForm ParserFunc
	}{
		JSON: func(r *http.Request) (p.DataProvider, *p.ZogIssue) {
			return zjson.Decode(r.Body)
		},
		Form: func(r *http.Request) (p.DataProvider, *p.ZogIssue) {
			if r.Form == nil { // Check in case user already parsed the form
				err := r.ParseForm()
				if err != nil {
					return nil, &p.ZogIssue{Code: zconst.IssueCodeZHTTPInvalidForm, Err: err}
				}
			}
			return form(r.Form, &formTag), nil
		},
		MultipartForm: func(r *http.Request) (p.DataProvider, *p.ZogIssue) {
			if r.MultipartForm == nil {
				// See this article on why/how to correctly parse multipart form data: https://medium.com/@owlwalks/dont-parse-everything-from-client-multipart-post-golang-9280d23cd4ad
				return nil, &p.ZogIssue{Code: zconst.IssueCodeZHTTPInvalidMultipartForm, Err: errors.New("You must parse multipart form data before using it with zhttp")}
			}
			return form(r.MultipartForm.Value, &formTag), nil
		},
		Query: func(r *http.Request) (p.DataProvider, *p.ZogIssue) {
			// This handles generic GET request from browser. We treat it as url.Values
			return form(r.URL.Query(), &queryParam), nil
		},
	},
}

type urlDataProvider struct {
	Data url.Values
	tag  *string
}

var _ p.DataProvider = urlDataProvider{}

func (u urlDataProvider) Get(key string) any {
	if !u.Data.Has(key) {
		return nil
	}

	// if query param ends with [] its always a slice
	if len(key) > 2 && key[len(key)-2:] == "[]" {
		return u.Data[key]
	}

	if len(u.Data[key]) > 1 {
		return u.Data[key]
	} else {
		return u.Data.Get(key)
	}
}

func (u urlDataProvider) GetByField(field reflect.StructField, fallback string) (any, string) {
	key := p.GetKeyFromField(field, fallback, u.tag)
	return u.Get(key), key
}

func (u urlDataProvider) GetNestedProvider(key string) p.DataProvider {
	return u
}
func (u urlDataProvider) GetUnderlying() any {
	return u.Data
}

func (u urlDataProvider) Len() int {
	return len(u.Data)
}

func (u urlDataProvider) Keys() iter.Seq[string] {
	return maps.Keys(u.Data)
}

// Parses JSON, Form & Query data from request based on Content-Type header
// WARNING: FOR JSON PARSING DOES NOT SUPPORT JSON ARRAYS OR PRIMITIVES
func request(r *http.Request) (p.DataProvider, *p.ZogIssue) {
	switch r.Method {
	case "GET":
		return Config.Parsers.Query(r)
	case "HEAD":
		return Config.Parsers.Query(r)
	default:
		// Content-Type follows this format: Content-Type: <media-type> [; parameter=value]
		typ, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
		switch typ {
		case "application/json":
			return Config.Parsers.JSON(r)
		case "application/x-www-form-urlencoded":
			return Config.Parsers.Form(r)
		case "multipart/form-data":
			return Config.Parsers.MultipartForm(r)
		default:
			return Config.Parsers.Query(r)
		}
	}
}

func form(data url.Values, tag *string) p.DataProvider {
	return urlDataProvider{Data: data, tag: tag}
}

// func params(data url.Values) p.DataProvider {
// 	return form(data)
// }

// Any zog schema that can parse into a destination, i.e z.Struct(), z.Ptr(z.Struct())...
type Parsable interface {
	Parse(data any, dest any, options ...zog.ExecOption) zog.ZogIssueList
}

type HttpParserSchema struct {
	s Parsable
}

// Wraps a schema so it can parse an *http.Request
// Usage:
// zhttp.HttpParser(schema).Parse(r, &dest)
func HttpParser(s Parsable) *HttpParserSchema {
	return &HttpParserSchema{s}
}

// Parses JSON, Form & Query data from the request based on the Content-Type header and then parses it into dest with the wrapped schema.
// If the request data cannot be parsed, a single root issue is returned and the schema is not run.
func (h *HttpParserSchema) Parse(r *http.Request, dest any, options ...zog.ExecOption) zog.ZogIssueList {
	data, issue := request(r)
	if issue == nil {
		return h.s.Parse(data, dest, options...)
	}

	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	// zhttp issue messages are defined for the struct type since request data is always an object
	ctx.AddIssue(issue.SetDType(zconst.TypeStruct))
	return errs.List
}
