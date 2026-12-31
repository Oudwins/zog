package internals

import "slices"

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

func NewPathBuilder() *PathBuilder {
	pb := PathBuilderPool.Get().(*PathBuilder)
	*pb = (*pb)[:0]
	return pb
}

type PathBuilder []string

func (p *PathBuilder) Push(path *string) *PathBuilder {
	*p = append(*p, *path)
	return p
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
	return slices.Clone(*p)
}

func (p *PathBuilder) String() string {
	return FlattenPath(*p)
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

func (p *PathBuilder) Free() {
	PathBuilderPool.Put(p)
}
