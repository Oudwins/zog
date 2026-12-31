package zog

import (
	"regexp"
	"testing"

	"github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/tutils"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestValidateStringOptionalByDefault(t *testing.T) {
	field := String().Len(3).Contains("foo").HasPrefix("pre").HasSuffix("fix")
	var dest string

	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "", dest)

	field = field.Required()

	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)

	field.Required().Optional()
}

func TestValidateStringOptional(t *testing.T) {
	field := String().Required().Optional()
	var dest string

	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "", dest)

	dest = "foo"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "foo", dest)
}

func TestValidateStringTrim(t *testing.T) {
	field := String().Required().Trim()
	var dest string = " foo "

	errs := field.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, "foo", dest)

	dest = "123"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, "123", dest)
}

func TestValidateStringTransform(t *testing.T) {
	field := String().Required().Transform(func(val *string, ctx Ctx) error {
		*val = *val + "_transformed"
		return nil
	})
	var dest string = "hello"

	errs := field.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, "hello_transformed", dest)
}

func TestValidateStringRequiredAborts(t *testing.T) {
	field := String().Required().Len(3)
	var dest string

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Len(t, errs, 1)
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestValidateStringCustomTest(t *testing.T) {
	field := String().TestFunc(func(val *string, ctx Ctx) bool {
		return *val == "test"
	}, Message("Invalid"))

	var dest string = "test"

	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "test", dest)

	dest = "not test"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "Invalid", errs[0].Message)
}

func TestValidateStringRequired(t *testing.T) {
	field := String().Required(Message("a"))
	var dest string

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, errs[0].Message, "a")

	dest = "foo"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "foo", dest)
}

func TestValidateStringDefault(t *testing.T) {
	field := String().Default("bar")
	var dest string

	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "bar", dest)

	dest = "foo"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "foo", dest)
}

func TestValidateStringCatch(t *testing.T) {
	field := String().Required().Min(5).Catch("error")
	var dest string = "x"

	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "error", dest)

	dest = "not error"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "not error", dest)
}

func TestValidateStringDefaultFuncAndCatchFunc(t *testing.T) {
	defaultCalls := 0
	catchCalls := 0
	field := String().Required().Min(5).
		DefaultFunc(func() string {
			defaultCalls++
			return "default"
		}).
		CatchFunc(func() string {
			catchCalls++
			return "caught"
		})
	var dest string

	errs := field.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, "default", dest)
	assert.Equal(t, 1, defaultCalls)
	assert.Equal(t, 0, catchCalls)

	dest = "x"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, "caught", dest)
	assert.Equal(t, 1, defaultCalls)
	assert.Equal(t, 1, catchCalls)
}

// VALIDATORS / Tests / Validators

func TestValidateStringLength(t *testing.T) {
	field := String().Len(3)
	var dest string = "foo"

	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "foo", dest)

	dest = "foobar"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)

	field = String().Min(5).Max(7)
	dest = "123456789"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)

	assert.Equal(t, "123456789", dest)

	field = String().Min(5).Max(7)
	dest = "1234567"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "1234567", dest)
}

func TestValidateStringEmail(t *testing.T) {
	field := String().Email()
	var dest string = "not an email"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)

	dest = "test@example.com"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "test@example.com", dest)
}

func TestValidateStringURL(t *testing.T) {
	field := String().URL()
	var dest string = "not a url"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)

	dest = "http://example.com"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "http://example.com", dest)
}

func TestStringValidateIP(t *testing.T) {
	field := String().IP()
	var dest string

	// Valid IPv4 cases
	dest = "192.168.1.1"
	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "127.0.0.1"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "255.255.255.255"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Valid IPv6 cases
	dest = "2001:db8::1"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "::1"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "2001:0db8:0000:0000:0000:ff00:0042:8329"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "::ffff:192.168.1.1"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "fe80::1"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Empty string is valid for optional field
	dest = ""
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Invalid cases
	dest = "not-an-ip"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "256.1.1.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "192.168.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "gggg::1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	// Required field with empty string
	requiredField := String().Required().IP()
	dest = ""
	errs = requiredField.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeRequired, errs[0].Code)
}

func TestStringValidateMAC(t *testing.T) {
	field := String().MAC()
	var dest string

	// Valid MAC addresses
	dest = "00:1A:2B:3C:4D:5E"
	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "00-1a-2b-3c-4d-5e"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "AA:BB:CC:DD:EE:FF"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Empty string is valid for optional field
	dest = ""
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Invalid cases
	dest = "not-a-mac"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeMAC, errs[0].Code)

	dest = "00:1A:2B:3C:4D:5G"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeMAC, errs[0].Code)

	dest = "00:1A:2B:3C:4D"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeMAC, errs[0].Code)

	// Negated check, i.e. Not().MAC()
	notField := String().Not().MAC()
	dest = "00:1A:2B:3C:4D:5E"
	errs = notField.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.NotIssueCode(zconst.IssueCodeMAC), errs[0].Code)

	dest = "not-a-mac"
	errs = notField.Validate(&dest)
	assert.Empty(t, errs)

	// Required field with empty string
	requiredField := String().Required().MAC()
	dest = ""
	errs = requiredField.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeRequired, errs[0].Code)
}


func TestStringValidateIPv4(t *testing.T) {
	field := String().IPv4()
	var dest string

	// Valid cases
	dest = "192.168.1.1"
	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "127.0.0.1"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Empty string is valid for optional field
	dest = ""
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Invalid cases
	dest = "256.1.1.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "not-an-ip"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	// IPv6 addresses should fail IPv4 validation
	dest = "2001:db8::1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "::1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	// IPv6-mapped IPv4 addresses should fail (rejected due to colon syntax)
	dest = "::ffff:192.168.1.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	// Additional IPv6-mapped IPv4 test cases (regression tests)
	dest = "0:0:0:0:0:ffff:192.0.2.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "::ffff:192.0.2.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	// Additional IPv6 test cases
	dest = "2001:0db8:0000:0000:0000:ff00:0042:8329"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "fe80::1%lo0"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	// Required field with empty string
	requiredField := String().Required().IPv4()
	dest = ""
	errs = requiredField.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeRequired, errs[0].Code)
}

func TestStringValidateIPv6(t *testing.T) {
	field := String().IPv6()
	var dest string

	// Valid IPv6 cases
	dest = "2001:db8::1"
	errs := field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "::1"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "2001:0db8:0000:0000:0000:ff00:0042:8329"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "fe80::1"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	dest = "2001:db8:85a3::8a2e:370:7334"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Empty string is valid for optional field
	dest = ""
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	// Invalid cases - IPv4 addresses should fail IPv6 validation
	dest = "192.168.1.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "127.0.0.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	// IPv6-mapped IPv4 addresses should fail pure IPv6 validation
	dest = "::ffff:192.168.1.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "not-an-ip"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	dest = "256.1.1.1"
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeIP, errs[0].Code)

	// Required field with empty string
	requiredField := String().Required().IPv6()
	dest = ""
	errs = requiredField.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, zconst.IssueCodeRequired, errs[0].Code)
}

func TestValidateStringHasPrefix(t *testing.T) {
	field := String().HasPrefix("pre")
	var dest string = "not prefixed"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)

	dest = "prefix"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "prefix", dest)
}

func TestValidateStringHasPrefixWithPlaceholderText(t *testing.T) {
	field := String().HasPrefix("{{value}}")
	dest := "not prefixed"

	errs := field.Validate(&dest)
	assert.Len(t, errs, 1)
	assert.Equal(t, "string must start with {{value}}", errs[0].Message)
}

func TestValidateStringHasPostfix(t *testing.T) {
	field := String().HasSuffix("fix")
	var dest string = "not postfixed"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)

	dest = "postfix"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "postfix", dest)
}

func TestValidateStringContains(t *testing.T) {
	field := String().Contains("contains", Message("custom contains"))
	var dest string = "does not contain"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom contains", errs[0].Message)

	dest = "contains"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "contains", dest)
}

func TestValidateStringContainsDigit(t *testing.T) {
	field := String().ContainsDigit(Message("custom digit"))
	var dest string = "no digit here"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom digit", errs[0].Message)

	dest = "1234"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "1234", dest)
}

func TestValidateStringContainsUpper(t *testing.T) {
	field := String().ContainsUpper(Message("custom upper"))
	var dest string = "no uppercase here"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom upper", errs[0].Message)

	dest = "UPPERCASE"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "UPPERCASE", dest)
}

func TestValidateStringContainsSpecial(t *testing.T) {
	field := String().ContainsSpecial(Message("custom special"))
	var dest string = "no special character here"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom special", errs[0].Message)

	dest = "!@#$%"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "!@#$%", dest)
}

func TestValidateStringOneOf(t *testing.T) {
	field := String().OneOf([]string{"apple", "banana", "cherry"}, Message("custom one of")).Required(Message("custom required"))
	var dest string = "orange"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom one of", errs[0].Message)

	dest = "banana"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)

	assert.Equal(t, "banana", dest)

	dest = ""
	errs = field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom required", errs[0].Message)
}

func TestValidateStringNotOneOf(t *testing.T) {
	field := String().Not().OneOf([]string{"apple", "banana"})
	dest := "orange"
	assert.Empty(t, field.Validate(&dest))
	dest = "banana"
	assert.Len(t, field.Validate(&dest), 1)
}

func TestValidateStringUUID(t *testing.T) {
	field := String().UUID(Message("custom uuid msg"))
	var dest string = "f81d4fae-7dec-11d0-a765-00a0c91e"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom uuid msg", errs[0].Message)

	dest = "f81d4fae-7dec-11d0-a765-00a0c91e6bf6"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, "f81d4fae-7dec-11d0-a765-00a0c91e6bf6", dest)

	dest = "F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, "F81D4FAE-7DEC-11D0-A765-00A0C91E6BF6", dest)
}

func TestValidateStringRegex(t *testing.T) {
	r := regexp.MustCompile("^[0-9]{2}$")
	field := String().Match(r, Message("custom regex msg"))
	var dest string = "f81d4fae-7dec-11d0-a765-00a0c91e"

	errs := field.Validate(&dest)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom regex msg", errs[0].Message)

	dest = "00"
	errs = field.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, "00", dest)
}

func TestValidateStringSchemaOption(t *testing.T) {
	var tp zconst.ZogType
	s := String(func(s ZogSchema) {
		tp = string(s.getType())
	})

	var result string = "123"
	err := s.Validate(&result)
	assert.Nil(t, err)
	assert.Equal(t, "123", result)
	assert.Equal(t, zconst.TypeString, tp)
}

func TestValidateStringGetType(t *testing.T) {
	s := String()
	assert.Equal(t, zconst.TypeString, s.getType())
}

func TestValidateStringNot(t *testing.T) {
	tests := map[string]struct {
		schema         *StringSchema[string]
		strVal         string
		expectedErrMap internals.ZogIssueList
	}{
		"not len success": {
			schema:         String().Not().Len(10).Contains("test"),
			strVal:         "test",
			expectedErrMap: nil,
		},
		"not len fail": {
			schema: String().Not().Len(4).Contains("t"),
			strVal: "test",
			expectedErrMap: internals.ZogIssueList{
				&internals.ZogIssue{
					Code:    "not_len",
					Params:  map[string]any{"len": 4},
					Dtype:   "string",
					Value:   tutils.PtrOf("test"),
					Message: "string must not be exactly 4 character(s)",
					Err:     nil,
				},
			},
		},
		"not email": {
			schema:         String().Not().Email(),
			strVal:         "not-an-email",
			expectedErrMap: nil,
		},
		"not email failure": {
			schema: String().Not().Email(),
			strVal: "test@test.com",
			expectedErrMap: internals.ZogIssueList{
				&internals.ZogIssue{
					Code:    "not_email",
					Params:  nil,
					Dtype:   "string",
					Value:   tutils.PtrOf("test@test.com"),
					Message: "must not be a valid email",
					Err:     nil,
				},
			},
		},
		"not with empty": {
			schema: String().Not().Len(1),
			strVal: "a",
			expectedErrMap: internals.ZogIssueList{
				&internals.ZogIssue{
					Code:    "not_len",
					Params:  map[string]any{"len": 1},
					Dtype:   "string",
					Value:   tutils.PtrOf("a"),
					Message: "string must not be exactly 1 character(s)",
					Err:     nil,
				},
			},
		},
		"not url": {
			schema:         String().Not().URL(),
			strVal:         "not a url",
			expectedErrMap: nil,
		},
		"not url failure": {
			schema: String().Not().URL(),
			strVal: "https://google.com",
			expectedErrMap: internals.ZogIssueList{
				&internals.ZogIssue{
					Code:    "not_url",
					Dtype:   "string",
					Value:   tutils.PtrOf("https://google.com"),
					Message: "must not be a valid URL",
					Err:     nil,
				},
			},
		},
		"not has prefix": {
			schema:         String().Not().HasPrefix("test_"),
			strVal:         "value",
			expectedErrMap: nil,
		},
		"not has prefix failure": {
			schema: String().Not().HasPrefix("test_"),
			strVal: "test_value",
			expectedErrMap: internals.ZogIssueList{
				&internals.ZogIssue{
					Code:    "not_prefix",
					Params:  map[string]any{"prefix": "test_"},
					Dtype:   "string",
					Value:   tutils.PtrOf("test_value"),
					Message: "string must not start with test_",
					Err:     nil,
				},
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			dest := tc.strVal
			errMap := tc.schema.Validate(&dest)
			assert.Equal(t, tc.expectedErrMap, errMap)
		})
	}
}
