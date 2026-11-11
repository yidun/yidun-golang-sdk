package callback

import (
	"encoding/json"
	"testing"

	"github.com/yidun/yidun-golang-sdk/yidun/service/antispam/image/v5/check/sync"
)

func TestImageCallbackResponseRuleID(t *testing.T) {
	const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"规则A","ruleId":67890}]}}]}]}}]}`

	var response sync.ImageCheckResponse
	if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
		t.Fatalf("unmarshal polling callback response: %v", err)
	}

	rule := pollingCallbackRule(t, &response)
	if rule.RuleId == nil {
		t.Fatal("rule ID should not be nil")
	}
	if got := *rule.RuleId; got != 67890 {
		t.Fatalf("unexpected rule ID: got %d, want %d", got, int64(67890))
	}
}

func TestImageCallbackResponseRuleIDMissing(t *testing.T) {
	const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"旧规则"}]}}]}]}}]}`

	var response sync.ImageCheckResponse
	if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
		t.Fatalf("unmarshal polling callback response: %v", err)
	}

	rule := pollingCallbackRule(t, &response)
	if rule.RuleId != nil {
		t.Fatalf("missing rule ID should stay nil, got %d", *rule.RuleId)
	}
}

func pollingCallbackRule(t *testing.T, response *sync.ImageCheckResponse) *sync.ImageV5SubLabelRule {
	t.Helper()

	if response.Result == nil || len(*response.Result) != 1 || (*response.Result)[0].Antispam == nil {
		t.Fatalf("unexpected polling callback result: %#v", response.Result)
	}
	labels := (*response.Result)[0].Antispam.Labels
	if labels == nil || len(*labels) != 1 || (*labels)[0].SubLabels == nil || len(*(*labels)[0].SubLabels) != 1 {
		t.Fatalf("unexpected polling callback labels: %#v", labels)
	}
	details := (*(*labels)[0].SubLabels)[0].Details
	if details == nil || len(details.Rules) != 1 || details.Rules[0] == nil {
		t.Fatalf("unexpected polling callback rules: %#v", details)
	}
	return details.Rules[0]
}
