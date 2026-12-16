package matcher

import (
	"go/ast"
	"iter"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/nunnatsa/ginkgolinter/internal/gomegahandler"
)

type MultipleMatchersMatcher struct {
	matherType Type
	matchers   []*Matcher
}

func (m *MultipleMatchersMatcher) Type() Type {
	return m.matherType
}

func (m *MultipleMatchersMatcher) MatcherName() string {
	if m.matherType.Is(OrMatherType) {
		return or
	}
	return and
}

func newMultipleMatchersMatcher(matherType Type, orig, clone []ast.Expr, pass *analysis.Pass, handler *gomegahandler.Handler) *MultipleMatchersMatcher {
	matchers := make([]*Matcher, len(orig))

	for i := range orig {
		nestedOrig, ok := orig[i].(*ast.CallExpr)
		if !ok {
			return nil
		}

		m := New(nestedOrig, clone[i].(*ast.CallExpr), pass, handler)
		if m == nil {
			return nil
		}

		m.reverseLogic = false

		matchers[i] = m
	}

	return &MultipleMatchersMatcher{
		matherType: matherType,
		matchers:   matchers,
	}
}

func (m *MultipleMatchersMatcher) GetMatchers() iter.Seq[*Matcher] {
	return slices.Values(m.matchers)
}
