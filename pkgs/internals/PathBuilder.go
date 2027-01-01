package internals

import "strconv"

// type PathBuilder string

// func (p PathBuilder) Push(path string) PathBuilder {
// 	if p == "" {
// 		return PathBuilder(path)
// 	}
// 	if path[0] == '[' {
// 		return p + PathBuilder(path)
// 	}
// 	return p + PathBuilder("."+path)
// }

// func (p PathBuilder) String() string {
// 	return string(p)
// }

// PathBuilder tracks the path to the value being executed. Rendering the path is left for when an issue needs it.
type PathBuilder []pathSegment

type pathSegment struct {
	key   string
	index int // position in a slice, or -1 if the segment is a key
}

func (s pathSegment) String() string {
	if s.index == -1 {
		return s.key
	}
	return "[" + strconv.Itoa(s.index) + "]"
}

func (p *PathBuilder) Push(path *string) *PathBuilder {
	*p = append(*p, pathSegment{key: *path, index: -1})
	return p
}

// PushIndex adds the segment of a slice item, like [3]
func (p *PathBuilder) PushIndex(idx int) {
	*p = append(*p, pathSegment{index: idx})
}

func (p *PathBuilder) Pop() {
	if len(*p) == 0 {
		return
	}
	*p = (*p)[:len(*p)-1]
}

func (p *PathBuilder) ToListClone() []string {
	if len(*p) == 0 {
		return nil
	}
	list := make([]string, len(*p))
	for i, s := range *p {
		list[i] = s.String()
	}
	return list
}

func (p *PathBuilder) String() string {
	return FlattenPath(p.ToListClone())
}

func FlattenPath(s []string) string {
	sb := NewStringBuilder()
	defer FreeStringBuilder(sb)
	for _, v := range s {
		if sb.Len() > 0 && v != "" && v[0] != '[' {
			sb.WriteString(".")
		}
		sb.WriteString(v)
	}
	return sb.String()
}
