package zjson

import (
	"bytes"
	"io"
	"strings"
	"testing"

	z "github.com/Oudwins/zog"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/stretchr/testify/assert"
)

func TestDecodeOmitEmpty(t *testing.T) {
	type User struct {
		Email string `json:"email,omitempty"`
	}

	schema := z.Struct(z.Shape{
		"email": z.String().Required(),
	})

	body := strings.NewReader(`{"other":"x"}`)

	var u User
	errs := schema.Parse(mustDecode(t, body), &u)
	assert.NotEmpty(t, errs)
	assert.Equal(t, []string{"email"}, errs[0].Path)
}

func TestDecodeRespectsJSONTagOnInitialismField(t *testing.T) {
	type SessionCreateRequest struct {
		Path      string `json:"path"`
		SessionID string `json:"sessionId,omitempty" zog:"sessionId"`
	}

	schema := z.Struct(z.Shape{
		"Path":      z.String().Required(),
		"SessionID": z.String().Optional(),
	})

	body := bytes.NewReader([]byte(`{"path":"/bin/x","sessionId":"XYZ-123"}`))

	var payload SessionCreateRequest
	errs := schema.Parse(mustDecode(t, body), &payload)
	assert.Empty(t, errs)
	assert.Equal(t, "/bin/x", payload.Path)
	assert.Equal(t, "XYZ-123", payload.SessionID)
}

func TestDecodeNonEmptyBodyUsesTaggedIssuePaths(t *testing.T) {
	type Person struct {
		Name  string `zog:"full_name"`
		Email string `json:"email_address"`
		Alias string `json:"public_alias" zog:"internal_alias"`
		Age   string
	}

	tests := []struct {
		name         string
		schemaKey    string
		expectedPath string
	}{
		{name: "zog tag", schemaKey: "Name", expectedPath: "full_name"},
		{name: "json tag", schemaKey: "Email", expectedPath: "email_address"},
		{name: "json tag takes precedence over zog tag", schemaKey: "Alias", expectedPath: "public_alias"},
		{name: "schema key fallback", schemaKey: "Age", expectedPath: "Age"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema := z.Struct(z.Shape{
				tt.schemaKey: z.String().Required(),
			})

			var person Person
			errs := schema.Parse(mustDecode(t, strings.NewReader(`{"other":true}`)), &person)
			if assert.NotEmpty(t, errs) {
				assert.Equal(t, []string{tt.expectedPath}, errs[0].Path)
			}
		})
	}
}

func TestDecodeEmptyBodyRespectsJSONTag(t *testing.T) {
	type User struct {
		Name string `json:"full_name"`
	}

	schema := z.Struct(z.Shape{
		"name": z.String().Min(2).Required(),
	})

	var u User
	errs := schema.Parse(mustDecode(t, strings.NewReader(`{}`)), &u)
	assert.NotEmpty(t, errs)
	assert.Equal(t, []string{"full_name"}, errs[0].Path)
}

func TestDecodeStrictUsesJSONTags(t *testing.T) {
	type User struct {
		Email string `json:"email_address"`
	}
	schema := z.Struct(z.Shape{
		"Email": z.String(),
	}).Strict()
	var u User

	errs := schema.Parse(mustDecode(t, strings.NewReader(`{"email_address":"a@b.c","other":1}`)), &u)

	if assert.Len(t, errs, 1) {
		assert.Equal(t, "unrecognized keys: [other]", errs[0].Message)
	}
	assert.Equal(t, "a@b.c", u.Email)
}

func mustDecode(t *testing.T, r io.Reader) p.DataProvider {
	dp, issue := Decode(r)
	assert.Nil(t, issue)
	return dp
}

type nestedCity struct {
	Name string `json:"name" zog:"zog_name"`
}

type nestedAddress struct {
	City nestedCity `json:"city"`
}

type nestedUser struct {
	Home   nestedAddress            `json:"home"`
	Past   []nestedAddress          `json:"past"`
	Work   *nestedAddress           `json:"work"`
	Others map[string]nestedAddress `json:"others"`
}

func nestedUserSchema() *z.DynamicStructSchema {
	address := z.Struct(z.Shape{
		"City": z.Struct(z.Shape{"Name": z.String().Required()}).Strict(),
	})
	return z.Struct(z.Shape{
		"Home":   address,
		"Past":   z.Slice(address),
		"Work":   z.Ptr(address),
		"Others": z.EXPERIMENTAL_MAP[string, nestedAddress](z.String(), z.Bind[nestedAddress](address)),
	})
}

func TestDecodeNestedStructsUseJSONTags(t *testing.T) {
	body := `{
		"home": {"city": {"name": "Paris"}},
		"past": [{"city": {"name": "Rome"}}, {"city": {"name": "Lima"}}],
		"work": {"city": {"name": "Oslo"}},
		"others": {"a": {"city": {"name": "Riga"}}}
	}`

	var u nestedUser
	errs := nestedUserSchema().Parse(mustDecode(t, strings.NewReader(body)), &u)

	assert.Empty(t, errs)
	assert.Equal(t, nestedUser{
		Home:   nestedAddress{nestedCity{"Paris"}},
		Past:   []nestedAddress{{nestedCity{"Rome"}}, {nestedCity{"Lima"}}},
		Work:   &nestedAddress{nestedCity{"Oslo"}},
		Others: map[string]nestedAddress{"a": {nestedCity{"Riga"}}},
	}, u)
}

func TestDecodeNestedIssuePathsUseJSONTags(t *testing.T) {
	// Covers a missing, a null and an empty object, and an object without the key
	body := `{
		"past": [{"city": null}, {"city": {}}],
		"work": {"city": {"zog_name": "Oslo"}},
		"others": {"a": {}}
	}`

	var u nestedUser
	errs := nestedUserSchema().Parse(mustDecode(t, strings.NewReader(body)), &u)

	paths := map[string]string{}
	for _, e := range errs {
		paths[strings.Join(e.Path, " ")+" "+e.Code] = e.Message
	}
	assert.Equal(t, map[string]string{
		"home city name required":         "is required",
		"past [0] city name required":     "is required",
		"past [1] city name required":     "is required",
		"work city name required":         "is required",
		"work city unrecognized_keys":     "unrecognized keys: [zog_name]",
		`others ["a"] city name required`: "is required",
	}, paths)
}

func TestDecodeNestedStrictUsesJSONTags(t *testing.T) {
	var u nestedUser
	errs := nestedUserSchema().Pick("Home").Parse(mustDecode(t, strings.NewReader(`{"home":{"city":{"name":"Paris","other":1}}}`)), &u)

	assert.Equal(t, map[string][]string{
		"home.city": {"unrecognized keys: [other]"},
	}, z.Issues.Flatten(errs))
	assert.Equal(t, "Paris", u.Home.City.Name)
}

// Execution contexts are pooled, so the tag of one parse must not reach the next
func TestDecodeTagDoesNotLeakIntoNextParse(t *testing.T) {
	type address struct {
		City string `json:"city"`
	}
	type user struct {
		Past []address `json:"past"`
	}
	explode := false
	schema := z.Struct(z.Shape{
		"Past": z.Slice(z.Struct(z.Shape{
			"City": z.String().Required().TestFunc(func(*string, z.Ctx) bool {
				if explode {
					panic("boom")
				}
				return true
			}),
		})),
	})
	// The top level schema is a slice, so nothing but the pooled context could provide a tag
	plain := z.Slice(z.Bind[address](z.Struct(z.Shape{"City": z.String().Required()})))

	for _, explode = range []bool{false, true} {
		for range 20 {
			parse := func() {
				schema.Parse(mustDecode(t, strings.NewReader(`{"past":[{"city":"Rome"}]}`)), &user{})
			}
			if explode {
				assert.Panics(t, parse)
			} else {
				parse()
			}
			var dest []address
			assert.Empty(t, plain.Parse([]any{map[string]any{"City": "Oslo"}}, &dest))
			assert.Equal(t, []address{{"Oslo"}}, dest)
		}
	}
}

// A nested provider applies its own tag to its fields, but not to its siblings
func TestDecodeNestedProviderTagDoesNotAffectSiblings(t *testing.T) {
	type country struct {
		Code string `json:"code"`
	}
	type address struct {
		Country country `json:"country"`
	}
	type user struct {
		Past []address
	}
	schema := z.Struct(z.Shape{
		"Past": z.Slice(z.Struct(z.Shape{
			"Country": z.Struct(z.Shape{"Code": z.String().Required()}),
		})),
	})

	var u user
	errs := schema.Parse(map[string]any{"Past": []any{
		mustDecode(t, strings.NewReader(`{"country":{"code":"IT"}}`)),
		map[string]any{"Country": map[string]any{"Code": "NO"}},
	}}, &u)

	assert.Empty(t, errs)
	assert.Equal(t, user{Past: []address{{country{"IT"}}, {country{"NO"}}}}, u)
}
