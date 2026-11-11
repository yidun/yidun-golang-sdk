package query

import (
	"encoding/json"
	"testing"

	"github.com/yidun/yidun-golang-sdk/yidun/service/antispam/image/v5/check/sync"
)

func TestImageQueryV2ResponseRuleID(t *testing.T) {
	const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"规则A","ruleId":24680}]}}]}]}}]}`

	var response ImageQueryV2Response
	if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
		t.Fatalf("unmarshal image query v2 response: %v", err)
	}

	rule := queryV2Rule(t, &response)
	if rule.RuleId == nil {
		t.Fatal("rule ID should not be nil")
	}
	if got := *rule.RuleId; got != 24680 {
		t.Fatalf("unexpected rule ID: got %d, want %d", got, int64(24680))
	}
}

func TestImageQueryV2ResponseRuleIDMissing(t *testing.T) {
	const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"旧规则"}]}}]}]}}]}`

	var response ImageQueryV2Response
	if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
		t.Fatalf("unmarshal image query v2 response: %v", err)
	}

	rule := queryV2Rule(t, &response)
	if rule.RuleId != nil {
		t.Fatalf("missing rule ID should stay nil, got %d", *rule.RuleId)
	}
}

func queryV2Rule(t *testing.T, response *ImageQueryV2Response) *sync.ImageV5SubLabelRule {
	t.Helper()

	if response.Result == nil || len(*response.Result) != 1 || (*response.Result)[0].Antispam == nil {
		t.Fatalf("unexpected query v2 result: %#v", response.Result)
	}
	labels := (*response.Result)[0].Antispam.Labels
	if labels == nil || len(*labels) != 1 || (*labels)[0].SubLabels == nil || len(*(*labels)[0].SubLabels) != 1 {
		t.Fatalf("unexpected query v2 labels: %#v", labels)
	}
	details := (*(*labels)[0].SubLabels)[0].Details
	if details == nil || len(details.Rules) != 1 || details.Rules[0] == nil {
		t.Fatalf("unexpected query v2 rules: %#v", details)
	}
	return details.Rules[0]
}
