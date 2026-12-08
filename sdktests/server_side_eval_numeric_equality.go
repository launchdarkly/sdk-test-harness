package sdktests

import (
	"encoding/json"
	"fmt"

	"github.com/launchdarkly/sdk-test-harness/v3/framework/ldtest"
	o "github.com/launchdarkly/sdk-test-harness/v3/framework/opt"
	"github.com/launchdarkly/sdk-test-harness/v3/mockld"

	"github.com/launchdarkly/go-sdk-common/v3/ldcontext"
	"github.com/launchdarkly/go-sdk-common/v3/ldreason"
	"github.com/launchdarkly/go-sdk-common/v3/ldvalue"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldbuilders"
	"github.com/launchdarkly/go-server-sdk-evaluation/v3/ldmodel"
	m "github.com/launchdarkly/go-test-helpers/v2/matchers"
)

// runServerSideEvalNumericEqualityTests verifies that the "in" operator compares numbers by value.
//
// JSON has one number type, so 99, 99.0 and 9.9e1 are the same value. Some JSON parsers decode 99 as an
// integer and 99.0 as a float. An exact-type equality check then treats the two values as different.
//
// The YAML data files cannot express these cases. The harness converts them through Go values, and Go
// writes the number 99.0 as 99. These tests use ldvalue.Raw, which keeps the exact JSON text of a context
// attribute or a clause value.
func runServerSideEvalNumericEqualityTests(t *ldtest.T) {
	type numericEqualityParams struct {
		contextValue string
		clauseValue  string
		shouldMatch  bool
	}
	params := []numericEqualityParams{
		{contextValue: "99.0", clauseValue: "99", shouldMatch: true},
		{contextValue: "99", clauseValue: "99.0", shouldMatch: true},
		{contextValue: "1e2", clauseValue: "100", shouldMatch: true},
		{contextValue: "100", clauseValue: "1e2", shouldMatch: true},
		{contextValue: "99.0001", clauseValue: "99", shouldMatch: false},
		{contextValue: "99", clauseValue: "99.0001", shouldMatch: false},
	}

	flagKey := func(index int) string { return fmt.Sprintf("numeric-equality-%d", index) }
	attrName := "attrname"
	ruleID := "ruleid"

	dataBuilder := mockld.NewServerSDKDataBuilder()
	for i, p := range params {
		flag := ldbuilders.NewFlagBuilder(flagKey(i)).Version(1).
			On(true).
			Variations(ldvalue.Bool(true), ldvalue.Bool(false)).
			FallthroughVariation(1).
			AddRule(ldbuilders.NewRuleBuilder().ID(ruleID).Variation(0).
				Clauses(ldbuilders.Clause(attrName, ldmodel.OperatorIn, ldvalue.Raw(json.RawMessage(p.clauseValue))))).
			Build()
		dataBuilder.Flag(flag)
	}

	dataSystem := NewSDKDataSystem(t, dataBuilder.Build())
	client := NewSDKClient(t, dataSystem)

	for i, p := range params {
		verb := "matches"
		if !p.shouldMatch {
			verb = "does not match"
		}
		desc := fmt.Sprintf("context value %s %s clause value %s", p.contextValue, verb, p.clauseValue)
		t.Run(desc, func(t *ldtest.T) {
			context := ldcontext.NewBuilder("user-key").
				SetValue(attrName, ldvalue.Raw(json.RawMessage(p.contextValue))).
				Build()

			var expected m.Matcher
			if p.shouldMatch {
				expected = m.AllOf(
					EvalResponseValue().Should(m.JSONEqual(true)),
					EvalResponseVariation().Should(m.Equal(o.Some(0))),
					EvalResponseReason().Should(EqualReason(ldreason.NewEvalReasonRuleMatch(0, ruleID))),
				)
			} else {
				expected = m.AllOf(
					EvalResponseValue().Should(m.JSONEqual(false)),
					EvalResponseVariation().Should(m.Equal(o.Some(1))),
					EvalResponseReason().Should(EqualReason(ldreason.NewEvalReasonFallthrough())),
				)
			}

			result := evaluateFlagDetail(t, client, flagKey(i), context, ldvalue.Bool(false))
			m.In(t).Assert(result, expected)
		})
	}
}
