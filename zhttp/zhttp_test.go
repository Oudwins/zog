package zhttp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	z "github.com/Oudwins/zog"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestRequest(t *testing.T) {
	formData := "name=JohnDoe&email=john@doe.com&age=30&isMarried=true&lights=on&cash=10.5&swagger=doweird"

	// Create a fake HTTP request with form data
	req, err := http.NewRequest("POST", "/submit", strings.NewReader(formData))
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	type User struct {
		Email     string  `zog:"email"`
		Name      string  `zog:"name"`
		Age       int     `zog:"age"`
		IsMarried bool    `zog:"isMarried"`
		Lights    bool    `zog:"lights"`
		Cash      float64 `zog:"cash"`
		Swagger   string  `zog:"swagger"`
	}
	schema := z.Struct(z.Shape{
		"email":     z.String().Email(),
		"name":      z.String().Min(3).Max(10),
		"age":       z.Int().GT(18),
		"isMarried": z.Bool().True(),
		"lights":    z.Bool().True(),
		"cash":      z.Float64().GT(10.0),
		"swagger": z.String().TestFunc(func(val *string, ctx z.Ctx) bool {
			return *val == "doweird"
		}),
	})
	u := User{}

	errs := HttpParser(schema).Parse(req, &u)

	assert.Equal(t, "john@doe.com", u.Email)
	assert.Equal(t, "JohnDoe", u.Name)
	assert.Equal(t, 30, u.Age)
	assert.True(t, u.IsMarried)
	assert.True(t, u.Lights)
	assert.Equal(t, 10.5, u.Cash)
	assert.Equal(t, u.Swagger, "doweird")
	assert.Empty(t, errs)
}

func TestRequestTyped(t *testing.T) {
	formData := "name=JohnDoe&email=john@doe.com&age=30&isMarried=true&lights=on&cash=10.5&swagger=doweird"

	// Create a fake HTTP request with form data
	req, err := http.NewRequest("POST", "/submit", strings.NewReader(formData))
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	type User struct {
		Email     string  `zog:"email"`
		Name      string  `zog:"name"`
		Age       int     `zog:"age"`
		IsMarried bool    `zog:"isMarried"`
		Lights    bool    `zog:"lights"`
		Cash      float64 `zog:"cash"`
		Swagger   string  `zog:"swagger"`
	}

	type UserShape struct {
		z.ZShapeFor[User]
		Email     z.SchemaFor[string]
		Name      z.SchemaFor[string]
		Age       z.SchemaFor[int]
		IsMarried z.SchemaFor[bool]
		Lights    z.SchemaFor[bool]
		Cash      z.SchemaFor[float64]
		Swagger   z.SchemaFor[string]
	}
	schema := z.Struct(UserShape{
		Email:     z.String().Email(),
		Name:      z.String().Min(3).Max(10),
		Age:       z.Int().GT(18),
		IsMarried: z.Bool().True(),
		Lights:    z.Bool().True(),
		Cash:      z.Float64().GT(10.0),
		Swagger: z.String().TestFunc(func(val *string, ctx z.Ctx) bool {
			return *val == "doweird"
		}),
	})
	u := User{}

	errs := HttpParser(schema).Parse(req, &u)

	assert.Equal(t, "john@doe.com", u.Email)
	assert.Equal(t, "JohnDoe", u.Name)
	assert.Equal(t, 30, u.Age)
	assert.True(t, u.IsMarried)
	assert.True(t, u.Lights)
	assert.Equal(t, 10.5, u.Cash)
	assert.Equal(t, u.Swagger, "doweird")
	assert.Empty(t, errs)
}

func TestRequestParams(t *testing.T) {
	formData := "thename=JohnDoe&mail=john@doe.com&theage=30&Married=true&light=on&money=10.5&swagger=doweird&swagger=swagger&q=test"

	// Create a fake HTTP request with query param data
	req, err := http.NewRequest("POST", "/submit?"+formData, nil)
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}

	type User struct {
		Email     string   `query:"mail"`
		Name      string   `query:"thename"`
		Age       int      `query:"theage"`
		IsMarried bool     `query:"Married"`
		Lights    bool     `query:"light"`
		Cash      float64  `query:"money"`
		Swagger   []string `zog:"random" query:"swagger"` // query takes priority over zog
		Q         string   `zog:"q"`
	}

	schema := z.Struct(z.Shape{
		"email":     z.String().Email(),
		"name":      z.String().Min(3).Max(10),
		"age":       z.Int().GT(18),
		"isMarried": z.Bool().True(),
		"lights":    z.Bool().True(),
		"cash":      z.Float64().GT(10.0),
		"swagger": z.Slice(
			z.String().Min(1)).Min(2),
		"q": z.String().Required(),
	})
	u := User{}
	errs := HttpParser(schema).Parse(req, &u)

	assert.Equal(t, "john@doe.com", u.Email)
	assert.Equal(t, "JohnDoe", u.Name)
	assert.Equal(t, 30, u.Age)
	assert.True(t, u.IsMarried)
	assert.True(t, u.Lights)
	assert.Equal(t, 10.5, u.Cash)
	assert.Equal(t, u.Swagger, []string{"doweird", "swagger"})
	assert.Equal(t, "test", u.Q)
	assert.Empty(t, errs)
}

func TestRequestParamsOnJsonContentType(t *testing.T) {
	formData := "name=JohnDoe&email=john@doe.com&age=30&isMarried=true&lights=on&cash=10.5&swagger=doweird&swagger=swagger&q=test"

	// Create a fake HTTP request with form data
	req, err := http.NewRequest("GET", "/submit?"+formData, nil)
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}

	type User struct {
		Email     string
		Name      string
		Age       int
		IsMarried bool
		Lights    bool
		Cash      float64
		Swagger   []string
		Q         string
	}

	schema := z.Struct(z.Shape{
		"email":     z.String().Email(),
		"name":      z.String().Min(3).Max(10),
		"age":       z.Int().GT(18),
		"isMarried": z.Bool().True(),
		"lights":    z.Bool().True(),
		"cash":      z.Float64().GT(10.0),
		"swagger": z.Slice(
			z.String().Min(1)).Min(2),
		"q": z.String().Required(),
	})
	u := User{}
	errs := HttpParser(schema).Parse(req, &u)

	assert.Equal(t, "john@doe.com", u.Email)
	assert.Equal(t, "JohnDoe", u.Name)
	assert.Equal(t, 30, u.Age)
	assert.True(t, u.IsMarried)
	assert.True(t, u.Lights)
	assert.Equal(t, 10.5, u.Cash)
	assert.Equal(t, u.Swagger, []string{"doweird", "swagger"})
	assert.Equal(t, "test", u.Q)
	assert.Empty(t, errs)
}

func TestRequestParamsOnDeleteMethodWithJsonContentType(t *testing.T) {
	// Create a fake HTTP request with JSON data
	jsonData := `{
		"userEmail": "john@doe.com",
		"userName": "JohnDoe",
		"userAge": 30,
		"userMarried": true,
		"userLights": true,
		"userMoney": 10.5,
		"userStyles": ["doweird", "swagger"],
		"userQuery": "test"
	}`

	req, err := http.NewRequest("DELETE", "/submit", strings.NewReader(jsonData))
	req.Header.Set("Content-Type", "application/json")
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}

	type User struct {
		Email     string   `json:"userEmail"`
		Name      string   `json:"userName"`
		Age       int      `json:"userAge"`
		IsMarried bool     `json:"userMarried"`
		Lights    bool     `json:"userLights"`
		Cash      float64  `json:"userMoney"`
		Swagger   []string `json:"userStyles"`
		Q         string   `json:"userQuery"`
	}

	schema := z.Struct(z.Shape{
		"email":     z.String().Email(),
		"name":      z.String().Min(3).Max(10),
		"age":       z.Int().GT(18),
		"isMarried": z.Bool().True(),
		"lights":    z.Bool().True(),
		"cash":      z.Float64().GT(10.0),
		"swagger": z.Slice(
			z.String().Min(1)).Min(2),
		"q": z.String().Required(),
	})
	u := User{}
	errs := HttpParser(schema).Parse(req, &u)

	assert.Equal(t, "john@doe.com", u.Email)
	assert.Equal(t, "JohnDoe", u.Name)
	assert.Equal(t, 30, u.Age)
	assert.True(t, u.IsMarried)
	assert.True(t, u.Lights)
	assert.Equal(t, 10.5, u.Cash)
	assert.Equal(t, u.Swagger, []string{"doweird", "swagger"})
	assert.Equal(t, "test", u.Q)
	assert.Empty(t, errs)
}

func TestRequestMissingFieldUsesTaggedIssuePath(t *testing.T) {
	type Person struct {
		ZogName   string `zog:"full_name"`
		QueryName string `query:"query_name" zog:"full_name"`
		FormName  string `form:"form_name" zog:"full_name"`
		JSONName  string `json:"json_name" zog:"full_name"`
	}

	tests := []struct {
		name         string
		method       string
		target       string
		body         string
		contentType  string
		schemaKey    string
		expectedPath string
	}{
		{name: "query zog tag fallback", method: "GET", target: "/?other=value", schemaKey: "ZogName", expectedPath: "full_name"},
		{name: "query tag precedence", method: "GET", target: "/?other=value", schemaKey: "QueryName", expectedPath: "query_name"},
		{name: "form zog tag fallback", method: "POST", target: "/", body: "other=value", contentType: "application/x-www-form-urlencoded", schemaKey: "ZogName", expectedPath: "full_name"},
		{name: "form tag precedence", method: "POST", target: "/", body: "other=value", contentType: "application/x-www-form-urlencoded", schemaKey: "FormName", expectedPath: "form_name"},
		{name: "json zog tag fallback", method: "POST", target: "/", body: `{"other":true}`, contentType: "application/json", schemaKey: "ZogName", expectedPath: "full_name"},
		{name: "json tag precedence", method: "POST", target: "/", body: `{"other":true}`, contentType: "application/json", schemaKey: "JSONName", expectedPath: "json_name"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, tt.target, strings.NewReader(tt.body))
			if !assert.NoError(t, err) {
				return
			}
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}

			schema := z.Struct(z.Shape{
				tt.schemaKey: z.String().Required(),
			})
			var person Person
			errs := HttpParser(schema).Parse(req, &person)
			if assert.NotEmpty(t, errs) {
				assert.Equal(t, []string{tt.expectedPath}, errs[0].Path)
			}
		})
	}
}

// Unit tests for url data provider
func TestUrlDataProviderGet(t *testing.T) {
	data := url.Values{
		"single":     []string{"value"},
		"multiple":   []string{"value1", "value2"},
		"array[]":    []string{"item1", "item2"},
		"emptyArray": []string{},
	}
	provider := urlDataProvider{Data: data}

	tests := []struct {
		name     string
		key      string
		expected any
	}{
		{"Single value", "single", "value"},
		{"Multiple values", "multiple", []string{"value1", "value2"}},
		{"Array notation", "array[]", []string{"item1", "item2"}},
		{"Empty array", "emptyArray", ""},
		{"Non-existent key", "nonexistent", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := provider.Get(tt.key)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUrlDataProviderGetNestedProvider(t *testing.T) {
	data := url.Values{"key": []string{"value"}}
	provider := urlDataProvider{Data: data}

	nestedProvider := provider.GetNestedProvider("any_key")
	assert.Equal(t, provider, nestedProvider)
}

func TestUrlDataProviderGetUnderlying(t *testing.T) {
	data := url.Values{"key": []string{"value"}}
	provider := urlDataProvider{Data: data}

	underlying := provider.GetUnderlying()
	assert.Equal(t, data, underlying)
}

func TestRequestContentTypeJSON(t *testing.T) {
	jsonBody := `{"name":"John","age":30}`
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	dp, err := request(req)
	assert.Nil(t, err)
	assert.Equal(t, "John", dp.Get("name"))
	assert.Equal(t, float64(30), dp.Get("age"))
}

func TestRequestContentTypeForm(t *testing.T) {
	formData := "name=John&age=30"
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(formData))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	dp, err := request(req)

	assert.Nil(t, err)
	assert.Equal(t, "John", dp.Get("name"))
	assert.Equal(t, "30", dp.Get("age"))
}

func TestRequestContentTypeDefault(t *testing.T) {
	req, _ := http.NewRequest("GET", "/test?name=John&age=30", nil)

	dp, err := request(req)

	assert.Nil(t, err)
	assert.Equal(t, "John", dp.Get("name"))
	assert.Equal(t, "30", dp.Get("age"))
}

func TestParseJsonValid(t *testing.T) {
	jsonData := `{"name":"John","age":30}`
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(jsonData))
	req.Header.Set("Content-Type", "application/json")

	dp, err := Config.Parsers.JSON(req)
	assert.Nil(t, err)
	assert.Equal(t, "John", dp.Get("name"))
	assert.Equal(t, float64(30), dp.Get("age"))
}

func TestParseJsonWithComplexContentType(t *testing.T) {
	jsonData := `{"name":"John","age":30}`
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(jsonData))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	dp, err := Config.Parsers.JSON(req)
	assert.Nil(t, err)
	assert.Equal(t, "John", dp.Get("name"))
	assert.Equal(t, float64(30), dp.Get("age"))
}

func TestParseJsonInvalid(t *testing.T) {
	invalidJSON := `{"name":"John","age":30`
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(invalidJSON))
	req.Header.Set("Content-Type", "application/json")

	dp, err := Config.Parsers.JSON(req)

	assert.Error(t, err)
	assert.Nil(t, dp)
	assert.Equal(t, zconst.IssueCodeInvalidJSON, err.Code)
}

func TestParseJsonWithNilValue(t *testing.T) {
	jsonData := `null`
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(jsonData))
	req.Header.Set("Content-Type", "application/json")

	dp, err := Config.Parsers.JSON(req)
	assert.NotNil(t, err)
	assert.Nil(t, dp)
}

func TestParseJsonWithEmptyObject(t *testing.T) {
	jsonData := `{}`
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(jsonData))
	req.Header.Set("Content-Type", "application/json")

	_, err := Config.Parsers.JSON(req)
	assert.Nil(t, err)
}

func TestParseDeeplyNestedJson(t *testing.T) {
	schema := HttpParser(z.Struct(z.Shape{
		"name": z.String().Required(),
		"nested1": z.Struct(z.Shape{
			"name": z.String().Required(),
			"nested3": z.Ptr(z.Struct(z.Shape{
				"name": z.String().Required(),
			})),
		}),
	}))
	type User struct {
		Name    string `json:"name"`
		Nested1 struct {
			Name    string `json:"name"`
			Nested3 *struct {
				Name string `json:"name"`
			} `json:"nested3"`
		} `json:"nested1"`
	}

	jsonData := `{"name":"John","nested1":{"name":"nested1"}}`
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(jsonData))
	req.Header.Set("Content-Type", "application/json")

	user := User{}
	errs := schema.Parse(req, &user)
	assert.Nil(t, errs)
	assert.Equal(t, "John", user.Name)
	assert.Equal(t, "nested1", user.Nested1.Name)
	assert.Nil(t, user.Nested1.Nested3)

}

func TestTopLevelOptionalStruct(t *testing.T) {
	type User struct {
		Name string `json:"name"`
	}
	type UserShape struct {
		z.ZShapeFor[User]
		Name z.SchemaFor[string]
	}
	schema := z.Ptr(z.Struct(UserShape{Name: z.String().Required()}))

	jsonData := `{}`
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(jsonData))
	req.Header.Set("Content-Type", "application/json")

	user := &User{}
	var parser *HttpParserSchema[**User] = HttpParser(schema)
	errs := parser.Parse(req, &user)
	assert.Nil(t, errs)
}

func TestForm(t *testing.T) {
	data := url.Values{
		"name": []string{"John"},
		"age":  []string{"30"},
	}

	dp := form(data, &formTag)

	assert.IsType(t, urlDataProvider{}, dp)
	assert.Equal(t, data, dp.(urlDataProvider).Data)
}

var schema = z.Struct(z.Shape{
	"mail": z.String().Email(),
})

type Data struct {
	Mail string
}

func TestOptionalEmailQueryParams(t *testing.T) {

	formData := ""
	// Create a fake HTTP request with query param data
	req, err := http.NewRequest("POST", "/submit?"+formData, nil)
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}

	var d Data

	errs := HttpParser(schema).Parse(req, &d)
	assert.Nil(t, errs)
}

func TestOptionalEmailFormData(t *testing.T) {
	formData := ""
	// Create a fake HTTP request with query param data
	req, err := http.NewRequest("POST", "/submit?", bytes.NewReader([]byte(formData)))
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var d Data

	errs := HttpParser(schema).Parse(req, &d)
	assert.Nil(t, errs)
}

func TestOptionalEmailJSON(t *testing.T) {

	formData, _ := json.Marshal(map[string]any{})
	// Create a fake HTTP request with query param data
	req, err := http.NewRequest("POST", "/submit?", bytes.NewReader([]byte(formData)))
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	var d Data

	errs := HttpParser(schema).Parse(req, &d)
	assert.Nil(t, errs)
}

func TestOptionalParse(t *testing.T) {
	type PaginationPagePageSize struct {
		Page     int64 `query:"page"`
		PageSize int64 `query:"pageSize"`
	}

	formData, _ := json.Marshal(map[string]any{})
	// Create a fake HTTP request with query param data
	req, err := http.NewRequest("POST", "/submit?", bytes.NewReader([]byte(formData)))
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	paginationSchema := HttpParser(z.Struct(z.Shape{
		"page":     z.Int64().Default(5).GTE(1),
		"pageSize": z.Int64().Default(10).GTE(1),
	}))

	var pagination PaginationPagePageSize
	errs := paginationSchema.Parse(req, &pagination)
	assert.Nil(t, errs)
	assert.Equal(t, int64(5), pagination.Page)
	assert.Equal(t, int64(10), pagination.PageSize)
}

func TestRequestStrictRejectsUnknownQueryParams(t *testing.T) {
	type Query struct {
		Name string `zog:"name"`
	}
	schema := z.Struct(z.Shape{
		"name": z.String(),
	}).Strict()
	req, err := http.NewRequest("GET", "/test?name=a&extra=1", nil)
	if err != nil {
		t.Fatalf("Error creating request: %v", err)
	}
	var q Query

	errs := HttpParser(schema).Parse(req, &q)

	assert.Equal(t, map[string][]string{
		zconst.ISSUE_KEY_ROOT: {"unrecognized keys: [extra]"},
	}, z.Issues.Flatten(errs))
	assert.Equal(t, "a", q.Name)
}

func TestHttpParserRequestParseIssues(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
		code        zconst.ZogIssueCode
		message     string
	}{
		{name: "invalid json", body: `{"name":`, contentType: "application/json", code: zconst.IssueCodeInvalidJSON, message: "invalid json body"},
		{name: "invalid form", body: "name=%zz", contentType: "application/x-www-form-urlencoded", code: zconst.IssueCodeZHTTPInvalidForm, message: "invalid form data"},
		{name: "unparsed multipart form", body: "", contentType: "multipart/form-data", code: zconst.IssueCodeZHTTPInvalidMultipartForm},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("POST", "/test", strings.NewReader(tt.body))
			if !assert.NoError(t, err) {
				return
			}
			req.Header.Set("Content-Type", tt.contentType)

			var d Data
			errs := HttpParser(schema).Parse(req, &d)
			if assert.Len(t, errs, 1) {
				assert.Equal(t, tt.code, errs[0].Code)
				assert.Nil(t, errs[0].Path)
				assert.Error(t, errs[0].Err)
				if tt.message != "" {
					assert.Equal(t, tt.message, errs[0].Message)
				}
			}
		})
	}
}

func TestHttpParserRequestParseIssueUsesExecOptions(t *testing.T) {
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(`{"name":`))
	req.Header.Set("Content-Type", "application/json")

	var d Data
	errs := HttpParser(schema).Parse(req, &d,
		z.WithCtxValue("msg", "custom"),
		z.WithIssueFormatter(func(e *z.ZogIssue, ctx z.Ctx) {
			e.SetMessage(ctx.Get("msg").(string) + ":" + e.Code)
		}),
	)
	assert.Equal(t, map[string][]string{
		zconst.ISSUE_KEY_ROOT: {"custom:" + zconst.IssueCodeInvalidJSON},
	}, z.Issues.Flatten(errs))
}

func TestHttpParserRequestParseIssueUsesWrappedSchemaType(t *testing.T) {
	req, _ := http.NewRequest("POST", "/test", strings.NewReader(`{"name":`))
	req.Header.Set("Content-Type", "application/json")

	var d *Data
	errs := HttpParser(z.Ptr(z.Bind[Data](schema))).Parse(req, &d)
	if assert.Len(t, errs, 1) {
		assert.Equal(t, zconst.TypeStruct, errs[0].Dtype)
		assert.Equal(t, "invalid json body", errs[0].Message)
	}
}

// Runs a request with test as the only test of its schema
func parseWithTest(test func(ctx z.Ctx) bool, options ...z.ExecOption) z.ZogIssueList {
	req, _ := http.NewRequest("GET", "/test?name=a", nil)
	var d struct{ Name string }
	s := z.Struct(z.Shape{"name": z.String().TestFunc(func(val *string, ctx z.Ctx) bool { return test(ctx) })})
	return HttpParser(s).Parse(req, &d, options...)
}

func TestHttpParserReturnedIssuesAreNotReused(t *testing.T) {
	fail := func(ctx z.Ctx) bool { return false }
	first := parseWithTest(fail)
	assert.Len(t, first, 1)
	issue, copied := first[0], *first[0]
	for range 100 {
		assert.Len(t, parseWithTest(fail), 1)
	}
	assert.Same(t, issue, first[0])
	assert.Equal(t, copied, *issue)
}

func TestHttpParserKeptCtxDoesNotLeakState(t *testing.T) {
	for range 100 {
		var kept z.Ctx
		parseWithTest(func(ctx z.Ctx) bool { kept = ctx; return true }, z.WithCtxValue("key", "secret"))
		kept.AddIssue(kept.Issue().SetMessage("late"))

		var got any
		assert.Empty(t, parseWithTest(func(ctx z.Ctx) bool { got = ctx.Get("key"); return true }))
		assert.Nil(t, got)
	}
}

func TestHttpParserPanicDoesNotReuseState(t *testing.T) {
	p.ClearPools()
	defer p.ClearPools()
	assert.PanicsWithValue(t, "boom", func() { parseWithTest(func(ctx z.Ctx) bool { panic("boom") }) })
	// Without New, Get only returns what a call put back
	p.ExecCtxPool.New = nil
	assert.Nil(t, p.ExecCtxPool.Get())
}

func TestRequestOneSchemaWithEveryTag(t *testing.T) {
	type Person struct {
		Name string `json:"json_name" query:"query_name" form:"form_name"`
	}
	schema := HttpParser(z.Struct(z.Shape{"name": z.String().Required()}).Strict())
	for range 2 {
		for _, tt := range []struct{ method, target, body, contentType string }{
			{method: "GET", target: "/?query_name=alice"},
			{method: "POST", target: "/", body: "form_name=alice", contentType: "application/x-www-form-urlencoded"},
			{method: "POST", target: "/", body: `{"json_name":"alice"}`, contentType: "application/json"},
		} {
			req, err := http.NewRequest(tt.method, tt.target, strings.NewReader(tt.body))
			assert.NoError(t, err)
			req.Header.Set("Content-Type", tt.contentType)
			var person Person
			assert.Empty(t, schema.Parse(req, &person))
			assert.Equal(t, "alice", person.Name)
		}
	}
}
