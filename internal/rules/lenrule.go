package rules

import (
	"go/token"

	"github.com/nunnatsa/ginkgolinter/config"
	"github.com/nunnatsa/ginkgolinter/internal/expression"
	"github.com/nunnatsa/ginkgolinter/internal/expression/actual"
	"github.com/nunnatsa/ginkgolinter/internal/expression/matcher"
	"github.com/nunnatsa/ginkgolinter/internal/reports"
)

const wrongLengthWarningTemplate = "wrong length assertion"

// LenRule discourages using the len() function directly in assertions with numeric comparisons.
// Instead, it recommends using the HaveLen matcher for specific lengths, or BeEmpty when checking for zero length.
//
// Example:
//
//	var s []string
//
//	// Not recommended:
//	Expect(len(s)).ToNot(Equal(0))
//	Expect(len(s)).ToNot(BeNumerically("==", 0))
//	Expect(len(s)).To(BeNumerically("!=", 0))
//	Expect(len(s)).To(BeNumerically(">", 0))
//	Expect(len(s) > 0).To(BeTrue())
//
//	// Preferred:
//	Expect(s).ToNot(BeEmpty())
//
//	// Not recommended:
//	Expect(len(s)).To(Equal(3))
//	Expect(len(s)).To(BeNumerically("==", 3))
//	Expect(len(s) == 3).To(BeTrue())
//
//	// Preferred:
//	Expect(s).To(HaveLen(3))
type LenRule struct{}

func (r *LenRule) Apply(gexp *expression.GomegaExpression, config config.Config, reportBuilder *reports.Builder) bool {
	if !r.isApplied(gexp, config) {
		return false
	}

	if r.fixExpression(gexp) {
		reportBuilder.AddIssue(true, wrongLengthWarningTemplate)
		return true
	}
	return false
}

func (r *LenRule) isApplied(gexp *expression.GomegaExpression, config config.Config) bool {
	if config.SuppressLen {
		return false
	}

	if gexp.ActualArgTypeIs(actual.LenFuncActualArgType) {
		if gexp.MatcherTypeIs(matcher.EqualMatcherType | matcher.BeZeroMatcherType) {
			return true
		}

		if gexp.MatcherTypeIs(matcher.BeNumericallyMatcherType) {
			mtchr := gexp.GetMatcherInfo().(*matcher.BeNumericallyMatcher)
			if mtchr.GetOp() == token.EQL || mtchr.GetOp() == token.NEQ || gexp.MatcherTypeIs(matcher.EqualZero|matcher.GreaterThanZero) {
				return true
			}
			return gexp.HaveLenAcceptsSubMatcher()
		}

		if gexp.MatcherTypeIs(matcher.MultipleMatcherMatherType) {
			return gexp.HaveLenAcceptsSubMatcher()
		}
	}

	if gexp.ActualArgTypeIs(actual.LenComparisonActualArgType) && gexp.MatcherTypeIs(matcher.BeTrueMatcherType|matcher.BeFalseMatcherType|matcher.EqualBoolValueMatcherType) {
		return true
	}

	return false
}

func (r *LenRule) fixExpression(gexp *expression.GomegaExpression) bool {
	if gexp.ActualArgTypeIs(actual.LenFuncActualArgType) {
		return r.fixEqual(gexp)
	}

	if gexp.ActualArgTypeIs(actual.LenComparisonActualArgType) {
		return r.fixComparison(gexp)
	}

	return false
}

func (r *LenRule) fixEqual(gexp *expression.GomegaExpression) bool {
	if gexp.MatcherTypeIs(matcher.EqualMatcherType) {
		gexp.SetLenNumericMatcher()

	} else if gexp.MatcherTypeIs(matcher.BeZeroMatcherType) {
		gexp.SetMatcherBeEmpty()

	} else if gexp.MatcherTypeIs(matcher.BeNumericallyMatcherType) {
		mtchr := gexp.GetMatcherInfo().(*matcher.BeNumericallyMatcher)
		op := mtchr.GetOp()

		if op == token.EQL {
			gexp.SetLenNumericMatcher()
		} else if op == token.NEQ {
			gexp.ReverseAssertionFuncLogic()
			gexp.SetLenNumericMatcher()
		} else if gexp.MatcherTypeIs(matcher.GreaterThanZero) {
			gexp.ReverseAssertionFuncLogic()
			gexp.SetMatcherBeEmpty()
		} else if gexp.HaveLenAcceptsSubMatcher() {
			gexp.SetMatcherWrapWithHaveLen()
		} else {
			return false
		}
	} else if gexp.MatcherTypeIs(matcher.MultipleMatcherMatherType) {
		gexp.SetMatcherWrapWithHaveLen()
	} else {
		return false
	}

	gexp.ReplaceActualWithItsFirstArg()
	return true
}

func (r *LenRule) fixComparison(gexp *expression.GomegaExpression) bool {
	actl := gexp.GetActualArg().(*actual.FuncComparisonPayload)

	switch op := actl.GetOp(); op {
	case token.EQL:
	case token.NEQ:
		gexp.ReverseAssertionFuncLogic()
	default:
		return fixNonEqualComparison(gexp, op, actl)
	}

	fixEqualComparison(gexp, actl)
	return true
}

func fixEqualComparison(gexp *expression.GomegaExpression, actl *actual.FuncComparisonPayload) {
	if gexp.MatcherTypeIs(matcher.BoolValueFalse) {
		gexp.ReverseAssertionFuncLogic()
	}

	if actl.IsValueZero() {
		gexp.SetMatcherBeEmpty()
	} else {
		gexp.SetMatcherLen(actl.GetValueExpr())
	}

	gexp.ReplaceActual(actl.GetFuncArg())
}

func fixNonEqualComparison(gexp *expression.GomegaExpression, op token.Token, actl *actual.FuncComparisonPayload) bool {
	if actl.ArgType().Is(actual.GreaterThanZero) {
		if !gexp.MatcherTypeIs(matcher.BoolValueFalse) {
			gexp.ReverseAssertionFuncLogic()
		}
		gexp.SetMatcherBeEmpty()
		gexp.ReplaceActual(actl.GetFuncArg())
		return true
	}

	if !gexp.HaveLenAcceptsSubMatcher() {
		return false
	}

	if gexp.MatcherTypeIs(matcher.BoolValueFalse) {
		gexp.ReverseAssertionFuncLogic()
	}
	gexp.SetMatcherBeNumerically(op, actl.GetValueExpr())
	gexp.SetMatcherWrapWithHaveLen()
	gexp.ReplaceActual(actl.GetFuncArg())
	return true
}
