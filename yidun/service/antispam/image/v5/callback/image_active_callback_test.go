package callback

import (
	"encoding/json"
	"testing"

	"github.com/yidun/yidun-golang-sdk/yidun/service/antispam/image/v5/check/sync"
)

func TestImageV5ActiveCallbackRuleID(t *testing.T) {
	const callbackJSON = `[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"规则A","ruleId":12345}]}}]}]}}]`
	request := NewImageV5ActiveCallbackRequest(map[string]string{"callbackData": callbackJSON})
	if request.CallbackData == nil {
		t.Fatal("callback data should not be nil")
	}

	var results []sync.ImageV5Result
	if err := json.Unmarshal([]byte(*request.CallbackData), &results); err != nil {
		t.Fatalf("unmarshal active callback: %v", err)
	}

	rule := activeCallbackRule(t, results)
	if rule.RuleId == nil {
		t.Fatal("rule ID should not be nil")
	}
	if got := *rule.RuleId; got != 12345 {
		t.Fatalf("unexpected rule ID: got %d, want %d", got, int64(12345))
	}
}

func TestImageV5ActiveCallbackRuleIDMissing(t *testing.T) {
	const callbackJSON = `[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"旧规则"}]}}]}]}}]`
	request := NewImageV5ActiveCallbackRequest(map[string]string{"callbackData": callbackJSON})

	var results []sync.ImageV5Result
	if err := json.Unmarshal([]byte(*request.CallbackData), &results); err != nil {
		t.Fatalf("unmarshal active callback: %v", err)
	}

	rule := activeCallbackRule(t, results)
	if rule.RuleId != nil {
		t.Fatalf("missing rule ID should stay nil, got %d", *rule.RuleId)
	}
}

func activeCallbackRule(t *testing.T, results []sync.ImageV5Result) *sync.ImageV5SubLabelRule {
	t.Helper()

	if len(results) != 1 || results[0].Antispam == nil || results[0].Antispam.Labels == nil {
		t.Fatalf("unexpected callback results: %#v", results)
	}
	labels := results[0].Antispam.Labels
	if len(*labels) != 1 || (*labels)[0].SubLabels == nil || len(*(*labels)[0].SubLabels) != 1 {
		t.Fatalf("unexpected callback labels: %#v", labels)
	}
	details := (*(*labels)[0].SubLabels)[0].Details
	if details == nil || len(details.Rules) != 1 || details.Rules[0] == nil {
		t.Fatalf("unexpected callback rules: %#v", details)
	}
	return details.Rules[0]
}
