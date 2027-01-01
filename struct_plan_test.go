package zog

import (
	"fmt"
	"iter"
	"maps"
	"reflect"
	"strings"
	"sync"
	"testing"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

// Two models that keep the same fields at different positions and under different keys
type planUser struct {
	Name string `zog:"user_name"`
	Age  int
}

type planPet struct {
	Age   int
	Owner string
	Name  string `zog:"pet_name"`
}

// A model of its own per n, so tests can use more struct types than a schema caches
func planModel(n int) reflect.Type {
	return reflect.StructOf([]reflect.StructField{
		{Name: fmt.Sprintf("Pad%d", n), Type: reflect.TypeFor[int]()},
		{Name: "Name", Type: reflect.TypeFor[string]()},
	})
}

func issuePaths(issues ZogIssueList) []string {
	var paths []string
	for _, issue := range issues {
		paths = append(paths, strings.Join(issue.Path, "."))
	}
	return paths
}

func TestStructTwoDestinationTypes(t *testing.T) {
	s := Struct(Shape{"name": String().Min(3), "age": Int().GT(0)})
	for range 2 {
		var user planUser
		assert.Empty(t, s.Parse(map[string]any{"user_name": "alice", "age": 30}, &user))
		assert.Equal(t, planUser{Name: "alice", Age: 30}, user)

		var pet planPet
		assert.Empty(t, s.Parse(map[string]any{"pet_name": "rex", "age": 4}, &pet))
		assert.Equal(t, planPet{Name: "rex", Age: 4}, pet)

		assert.Equal(t, []string{"user_name"}, issuePaths(s.Parse(map[string]any{"user_name": "a", "age": 1}, &user)))
		assert.Equal(t, []string{"pet_name"}, issuePaths(s.Parse(map[string]any{"pet_name": "a", "age": 1}, &pet)))
	}
}

func TestStructManyDestinationTypes(t *testing.T) {
	s := Struct(Shape{"name": String().Required()})
	for range 2 {
		for n := range maxStructPlans + 4 {
			dest := reflect.New(planModel(n))
			assert.Empty(t, s.Parse(map[string]any{"name": "alice"}, dest.Interface()))
			assert.Equal(t, "alice", dest.Elem().FieldByName("Name").String())
		}
	}
	assert.Len(t, *s.plans.list.Load(), maxStructPlans)
}

func TestStructConcurrentFirstUse(t *testing.T) {
	for range 50 {
		s := Struct(Shape{"name": String().Min(3), "age": Int().GT(0)}).Strict()
		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-start
				var user planUser
				assert.Empty(t, s.Parse(map[string]any{"user_name": "alice", "age": 30}, &user))
				assert.Equal(t, planUser{Name: "alice", Age: 30}, user)
			}()
			go func() {
				defer wg.Done()
				<-start
				var pet planPet
				assert.Empty(t, s.Parse(map[string]any{"pet_name": "rex", "age": 4}, &pet))
				assert.Equal(t, planPet{Name: "rex", Age: 4}, pet)
			}()
		}
		close(start)
		wg.Wait()
	}
}

func TestStructInputTags(t *testing.T) {
	type model struct {
		Name string `json:"j,omitempty" query:"q" form:"f" env:"E" zog:"z"`
		Nick string `zog:"nick_name"`
		Age  int
	}
	s := Struct(Shape{"name": String().Required(), "nick": String().Required(), "age": Int().Required()}).Strict()
	keys := map[string]string{"json": "j", "query": "q", "form": "f", "env": "E", "other": "z"}
	for range 2 {
		for tag, key := range keys {
			var dest model
			assert.Empty(t, s.Parse(p.NewMapDataProvider(map[string]any{key: "alice", "nick_name": "al", "age": 30}, &tag), &dest), tag)
			assert.Equal(t, model{Name: "alice", Nick: "al", Age: 30}, dest, tag)

			assert.Empty(t, s.Parse(p.NewMapDataProvider(map[string]string{key: "bob", "nick_name": "bo", "age": "31"}, &tag), &dest), tag)
			assert.Equal(t, model{Name: "bob", Nick: "bo", Age: 31}, dest, tag)

			// An empty map becomes an EmptyDataProvider that keeps the tag
			issues := s.Parse(p.NewMapDataProvider(map[string]any{}, &tag), &dest)
			assert.Equal(t, []string{key, "nick_name", "age"}, issuePaths(issues), tag)
		}
		var dest model
		assert.Empty(t, s.Parse(map[string]any{"z": "alice", "nick_name": "al", "age": 30}, &dest))
		assert.Equal(t, model{Name: "alice", Nick: "al", Age: 30}, dest)
	}
}

func TestStructNumericMapInput(t *testing.T) {
	s := Struct(Shape{"age": Int().Required()}).Strict()
	var dest planUser
	assert.Empty(t, s.Parse(map[string]int{"age": 30}, &dest))
	assert.Equal(t, 30, dest.Age)
	assert.NotEmpty(t, s.Parse(map[string]int{"age": 30, "other": 1}, &dest))
}

// A provider written outside of Zog, with its own idea of what the key of a field is
type upperProvider struct {
	data map[string]any
}

func (u upperProvider) Get(key string) any { return u.data[key] }
func (u upperProvider) GetByField(field reflect.StructField, _ string) (any, string) {
	key := strings.ToUpper(field.Name)
	return u.data[key], key
}
func (u upperProvider) GetNestedProvider(string) p.DataProvider { return u }
func (u upperProvider) GetUnderlying() any                      { return u.data }
func (u upperProvider) Len() int                                { return len(u.data) }
func (u upperProvider) Keys() iter.Seq[string]                  { return maps.Keys(u.data) }

// A provider that embeds one of Zog's and only changes the keys
type embeddingProvider struct {
	*p.MapDataProvider[any]
}

func (e embeddingProvider) GetByField(field reflect.StructField, _ string) (any, string) {
	key := strings.ToUpper(field.Name)
	return e.Get(key), key
}

func TestStructCustomDataProvider(t *testing.T) {
	providers := map[string]func(map[string]any) p.DataProvider{
		"own":       func(m map[string]any) p.DataProvider { return upperProvider{m} },
		"embedding": func(m map[string]any) p.DataProvider { return embeddingProvider{&p.MapDataProvider[any]{M: m}} },
	}
	for name, provider := range providers {
		t.Run(name, func(t *testing.T) {
			s := Struct(Shape{"name": String().Required(), "age": Int().Required()}).Strict()
			// Cache the keys of a known provider first. The custom one must not get them
			assert.Empty(t, s.Parse(map[string]any{"user_name": "alice", "age": 30}, &planUser{}))

			var dest planUser
			assert.Empty(t, s.Parse(provider(map[string]any{"NAME": "bob", "AGE": 31}), &dest))
			assert.Equal(t, planUser{Name: "bob", Age: 31}, dest)

			issues := s.Parse(provider(map[string]any{"NAME": "bob"}), &dest)
			assert.Equal(t, []string{"AGE"}, issuePaths(issues))

			issues = s.Parse(provider(map[string]any{"NAME": "bob", "AGE": 31, "age": 1}), &dest)
			if assert.Len(t, issues, 1) {
				assert.Equal(t, []string{"age"}, issues[0].Params[zconst.IssueCodeUnrecognizedKeys])
			}
		})
	}
}

func TestStructDerivedAfterUse(t *testing.T) {
	base := Struct(Shape{"name": String().Min(3), "age": Int().GT(0)})
	invalid := map[string]any{"user_name": "a", "age": -1}
	assert.Equal(t, []string{"user_name", "age"}, issuePaths(base.Parse(invalid, &planUser{})))

	assert.Equal(t, []string{"user_name"}, issuePaths(base.Pick("name").Parse(invalid, &planUser{})))
	assert.Equal(t, []string{"age"}, issuePaths(base.Omit("name").Parse(invalid, &planUser{})))
	assert.Equal(t, []string{"user_name"}, issuePaths(base.Extend(Shape{"age": Int()}).Parse(invalid, &planUser{})))
	assert.Equal(t, []string{"age"}, issuePaths(base.Merge(Struct(Shape{"name": String()})).Parse(invalid, &planUser{})))

	assert.Equal(t, []string{"user_name", "age"}, issuePaths(base.Parse(invalid, &planUser{})))
}

func TestStructIssueOrder(t *testing.T) {
	type embedded struct{ B, A string }
	type model struct {
		Z string
		embedded
		C string
	}
	req := func() ZogSchema { return String().Required() }
	want := []string{"z", "b", "a", "c"}
	for range 20 {
		s := Struct(Shape{"a": req(), "b": req(), "c": req(), "z": req()})
		assert.Equal(t, want, issuePaths(s.Parse(map[string]any{}, &model{})))
		s = Struct(Shape{"a": req(), "c": req()}).Extend(Shape{"b": req(), "z": req()})
		assert.Equal(t, want, issuePaths(s.Parse(map[string]any{}, &model{})))
	}
}

func TestStructMissingFieldOrder(t *testing.T) {
	missing := func(s *DynamicStructSchema) (messages []string) {
		for _, issue := range s.Parse(map[string]any{}, &planUser{}) {
			messages = append(messages, issue.Err.Error())
		}
		return messages
	}
	want := missing(Struct(Shape{"x1": String()}))
	want = append(want, missing(Struct(Shape{"x2": String()}))...)
	want = append(want, missing(Struct(Shape{"x3": String()}))...)
	assert.Len(t, want, 3)
	for range 20 {
		assert.Equal(t, want, missing(Struct(Shape{"x3": String(), "x1": String(), "x2": String()})))
		assert.Equal(t, want, missing(Struct(Shape{}).Pick("x2", "x3", "x1")))
		assert.Equal(t, want, missing(Struct(Shape{"x3": String()}).Extend(Shape{"x1": String(), "x2": String()})))
	}
}

// Both keys resolve to the field Name. The extension keeps running after the base
func TestStructExtendSameFieldOrder(t *testing.T) {
	set := func(val string) ZogSchema {
		return String().Transform(func(ptr *string, _ Ctx) error { *ptr = val; return nil })
	}
	type model struct{ Name string }
	for range 20 {
		var dest model
		assert.Empty(t, Struct(Shape{"name": set("base")}).Extend(Shape{"Name": set("extension")}).Parse(map[string]any{"name": "a", "Name": "b"}, &dest))
		assert.Equal(t, "extension", dest.Name)
	}
}

type planTypedShape struct {
	ZShapeFor[planUser]
	Age  SchemaFor[int]
	Name SchemaFor[string]
}

func TestStructTypedIssueOrder(t *testing.T) {
	s := Struct(planTypedShape{Age: Int().Required(), Name: String().Required()})
	for range 2 {
		assert.Equal(t, []string{"Age", "user_name"}, issuePaths(s.Parse(map[string]any{}, &planUser{})))
	}
	tag := "json"
	assert.Equal(t, []string{"Age", "user_name"}, issuePaths(s.Parse(p.NewMapDataProvider(map[string]any{}, &tag), &planUser{})))
	assert.Equal(t, []string{"user_name"}, issuePaths(s.Pick("Name").Parse(map[string]any{}, &planUser{})))
	assert.Equal(t, []string{"Age"}, issuePaths(s.Omit("Name").Parse(map[string]any{}, &planUser{})))
	extended := s.Extend(planTypedShape{Age: Int()})
	assert.Equal(t, []string{"user_name"}, issuePaths(extended.Parse(map[string]any{}, &planUser{})))
	assert.Equal(t, []string{"Age", "user_name"}, issuePaths(extended.Merge(s).Parse(map[string]any{}, &planUser{})))
}

func TestStructZeroValue(t *testing.T) {
	s := &DynamicStructSchema{}
	assert.Empty(t, s.Parse(map[string]any{"user_name": "alice"}, &planUser{}))
	assert.NotEmpty(t, s.Extend(Shape{"name": String().Min(3)}).Parse(map[string]any{"user_name": "a"}, &planUser{}))
}
