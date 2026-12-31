package zog

import (
	"reflect"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateStructTwoDestinationTypes(t *testing.T) {
	s := Struct(Shape{"name": String().Min(3), "age": Int().GT(0)})
	for range 2 {
		assert.Empty(t, s.Validate(&planUser{Name: "alice", Age: 30}))
		assert.Empty(t, s.Validate(&planPet{Name: "rex", Age: 4}))
		assert.Equal(t, []string{"user_name"}, issuePaths(s.Validate(&planUser{Name: "a", Age: 30})))
		assert.Equal(t, []string{"pet_name"}, issuePaths(s.Validate(&planPet{Name: "a", Age: 4})))
	}
}

func TestValidateStructManyDestinationTypes(t *testing.T) {
	s := Struct(Shape{"name": String().Required()})
	for range 2 {
		for n := range maxStructPlans + 4 {
			dest := reflect.New(planModel(n))
			assert.Equal(t, []string{"name"}, issuePaths(s.Validate(dest.Interface())))
			dest.Elem().FieldByName("Name").SetString("alice")
			assert.Empty(t, s.Validate(dest.Interface()))
		}
	}
}

func TestValidateStructConcurrentFirstUse(t *testing.T) {
	for range 50 {
		s := Struct(Shape{"name": String().Min(3), "age": Int().GT(0)})
		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(2)
			go func() {
				defer wg.Done()
				<-start
				assert.Equal(t, []string{"user_name"}, issuePaths(s.Validate(&planUser{Name: "a", Age: 30})))
			}()
			go func() {
				defer wg.Done()
				<-start
				assert.Equal(t, []string{"pet_name"}, issuePaths(s.Validate(&planPet{Name: "a", Age: 4})))
			}()
		}
		close(start)
		wg.Wait()
	}
}

// Validate has no input, so only the zog tag names a field
func TestValidateStructInputTags(t *testing.T) {
	type model struct {
		Name string `json:"j" query:"q" form:"f" env:"E" zog:"z"`
		Nick string `json:"j2" query:"q2" form:"f2" env:"E2"`
	}
	s := Struct(Shape{"name": String().Required(), "nick": String().Required()})
	for range 2 {
		assert.Equal(t, []string{"z", "nick"}, issuePaths(s.Validate(&model{})))
	}
}

// Parsing with a provider whose keys Zog does not know must not affect the paths of Validate
func TestValidateStructAfterCustomDataProvider(t *testing.T) {
	s := Struct(Shape{"name": String().Required(), "age": Int().Required()})
	assert.Equal(t, []string{"NAME", "AGE"}, issuePaths(s.Parse(upperProvider{}, &planUser{})))
	assert.Equal(t, []string{"user_name", "age"}, issuePaths(s.Validate(&planUser{})))
}

func TestValidateStructDerivedAfterUse(t *testing.T) {
	base := Struct(Shape{"name": String().Min(3), "age": Int().GT(0)})
	invalid := &planUser{Name: "a", Age: -1}
	assert.Equal(t, []string{"user_name", "age"}, issuePaths(base.Validate(invalid)))

	assert.Equal(t, []string{"user_name"}, issuePaths(base.Pick("name").Validate(invalid)))
	assert.Equal(t, []string{"age"}, issuePaths(base.Omit("name").Validate(invalid)))
	assert.Equal(t, []string{"user_name"}, issuePaths(base.Extend(Shape{"age": Int()}).Validate(invalid)))
	assert.Equal(t, []string{"age"}, issuePaths(base.Merge(Struct(Shape{"name": String()})).Validate(invalid)))

	assert.Equal(t, []string{"user_name", "age"}, issuePaths(base.Validate(invalid)))
}

func TestValidateStructIssueOrder(t *testing.T) {
	type embedded struct{ B, A string }
	type model struct {
		Z string
		embedded
		C string
	}
	req := func() ZogSchema { return String().Required() }
	for range 20 {
		s := Struct(Shape{"a": req(), "b": req(), "c": req(), "z": req()})
		assert.Equal(t, []string{"z", "b", "a", "c"}, issuePaths(s.Validate(&model{})))
	}
}

func TestValidateStructTypedIssueOrder(t *testing.T) {
	s := Struct(planTypedShape{Age: Int().Required(), Name: String().Required()})
	for range 2 {
		assert.Equal(t, []string{"Age", "user_name"}, issuePaths(s.Validate(&planUser{})))
	}
	assert.Equal(t, []string{"user_name"}, issuePaths(s.Pick("Name").Validate(&planUser{})))
	assert.Equal(t, []string{"Age"}, issuePaths(s.Omit("Name").Validate(&planUser{})))
}

func TestValidateStructZeroValue(t *testing.T) {
	assert.Empty(t, (&DynamicStructSchema{}).Validate(&planUser{}))
}
