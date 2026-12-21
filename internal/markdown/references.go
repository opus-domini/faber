package markdown

import (
	"maps"

	"github.com/yuin/goldmark/v2/ast"
)

// PreservesLinks compares each surviving link or image at its new byte
// offset. A negative offset identifies content deliberately removed.
// Reference definitions can affect a use anywhere in the same document.
func PreservesLinks(before, after []byte, offset func(int) int) bool {
	return maps.Equal(linkTargets(before, offset), linkTargets(after, func(i int) int { return i }))
}

// PreservesLinksOutside compares the untouched passages of two documents.
// Both sets of edited spans must be in source order and disjoint.
func PreservesLinksOutside(before, after []byte, removed, added []Span) bool {
	return maps.Equal(linkTargets(before, outside(removed)), linkTargets(after, outside(added)))
}

// Walk the links in source order, counting only the bytes common to both
// revisions. Definitions in edited spans still resolve across the document.
func outside(spans []Span) func(int) int {
	skipped := 0
	return func(pos int) int {
		for len(spans) > 0 && pos >= spans[0].End {
			skipped += spans[0].End - spans[0].Start
			spans = spans[1:]
		}
		if len(spans) > 0 && pos >= spans[0].Start {
			return -1
		}
		return pos - skipped
	}
}

type linkTarget struct {
	destination, title string
	image              bool
}

func linkTargets(data []byte, offset func(int) int) map[int]linkTarget {
	out := map[int]linkTarget{}
	_ = ast.Walk(commonMark.Parse(data), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			var target linkTarget
			switch node := n.(type) {
			case *ast.Link:
				target = linkTarget{node.Destination.Value(data), node.Title.Value(data), false}
			case *ast.Image:
				target = linkTarget{node.Destination.Value(data), node.Title.Value(data), true}
			default:
				return ast.WalkContinue, nil
			}
			if at := offset(n.Pos()); at >= 0 {
				out[at] = target
			}
		}
		return ast.WalkContinue, nil
	})
	return out
}
