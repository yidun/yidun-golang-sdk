package sync

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLlmKeyWordLocationsJSON(t *testing.T) {
	const payload = `{"keyword":"建党100周年特别版","locations":[{"keyword":"建党100周年特别版","x1":0.1094,"y1":0.7299,"x2":0.5135,"y2":0.7839}]}`

	var result LlmKeyWord
	if err := json.Unmarshal([]byte(payload), &result); err != nil {
		t.Fatalf("unmarshal LLM locations: %v", err)
	}
	if result.Keyword == nil || *result.Keyword != "建党100周年特别版" {
		t.Fatalf("unexpected keyword: %v", result.Keyword)
	}
	if len(result.Locations) != 1 || result.Locations[0] == nil {
		t.Fatalf("unexpected locations: %#v", result.Locations)
	}
	location := result.Locations[0]
	if location.Keyword == nil || *location.Keyword != "建党100周年特别版" ||
		location.X1 == nil || location.Y1 == nil || location.X2 == nil || location.Y2 == nil {
		t.Fatalf("unexpected location: %#v", location)
	}

	keywordOnly, err := json.Marshal(LlmKeyWord{Keyword: result.Keyword})
	if err != nil {
		t.Fatalf("marshal keyword-only LLM result: %v", err)
	}
	if strings.Contains(string(keywordOnly), "locations") {
		t.Fatalf("nil locations should be omitted: %s", keywordOnly)
	}
}

func TestImageCheckResponseUnmarshalLlmExtension(t *testing.T) {
	const extension = ` {"riskCode":"A01","score":0.98} `
	const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"llm":{"extension":" {\"riskCode\":\"A01\",\"score\":0.98} "}}}] }]}}]}`

	var response ImageCheckResponse
	if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
		t.Fatalf("unmarshal image check response: %v", err)
	}
	if response.Result == nil || len(*response.Result) != 1 {
		t.Fatalf("unexpected result: %#v", response.Result)
	}
	antispam := (*response.Result)[0].Antispam
	if antispam == nil || antispam.Labels == nil || len(*antispam.Labels) != 1 {
		t.Fatalf("unexpected antispam labels: %#v", antispam)
	}
	subLabels := (*antispam.Labels)[0].SubLabels
	if subLabels == nil || len(*subLabels) != 1 {
		t.Fatalf("unexpected subLabels: %#v", subLabels)
	}
	details := (*subLabels)[0].Details
	if details == nil || details.Llm == nil || details.Llm.Extension == nil {
		t.Fatalf("unexpected llm details: %#v", details)
	}
	if got := *details.Llm.Extension; got != extension {
		t.Fatalf("extension mismatch: got %q, want %q", got, extension)
	}
	if details.Llm.Keyword != nil {
		t.Fatalf("extension-only response should keep keyword nil, got %q", *details.Llm.Keyword)
	}
}

func TestImageCheckResponseUnmarshalRuleID(t *testing.T) {
	const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"规则A","ruleId":9007199254740993}]}}]}]}}]}`

	var response ImageCheckResponse
	if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
		t.Fatalf("unmarshal image check response: %v", err)
	}

	rule := firstImageRule(t, &response)
	if rule.Name == nil {
		t.Fatal("rule name should not be nil")
	}
	if got := *rule.Name; got != "规则A" {
		t.Fatalf("unexpected rule name: got %q, want %q", got, "规则A")
	}
	if rule.RuleId == nil {
		t.Fatal("rule ID should not be nil")
	}
	if got := *rule.RuleId; got != 9007199254740993 {
		t.Fatalf("unexpected rule ID: got %d, want %d", got, int64(9007199254740993))
	}
}

func TestImageCheckResponseRuleIDCompatibility(t *testing.T) {
	t.Run("RuleIDMissing", func(t *testing.T) {
		const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"旧规则"}]}}]}]}}]}`

		var response ImageCheckResponse
		if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
			t.Fatalf("unmarshal image check response: %v", err)
		}

		rule := firstImageRule(t, &response)
		if rule.Name == nil || *rule.Name != "旧规则" {
			t.Fatalf("unexpected rule name: %v", rule.Name)
		}
		if rule.RuleId != nil {
			t.Fatalf("missing rule ID should stay nil, got %d", *rule.RuleId)
		}
	})

	t.Run("RulesNull", func(t *testing.T) {
		const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":null}}]}]}}]}`

		var response ImageCheckResponse
		if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
			t.Fatalf("unmarshal image check response with null rules: %v", err)
		}

		details := firstImageDetails(t, &response)
		if details.Rules != nil {
			t.Fatalf("null rules should stay nil, got %#v", details.Rules)
		}
	})

	t.Run("RuleIDNull", func(t *testing.T) {
		const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{"rules":[{"name":"旧规则","ruleId":null}]}}]}]}}]}`

		var response ImageCheckResponse
		if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
			t.Fatalf("unmarshal image check response with null rule ID: %v", err)
		}

		rule := firstImageRule(t, &response)
		if rule.RuleId != nil {
			t.Fatalf("null rule ID should stay nil, got %d", *rule.RuleId)
		}
	})

	t.Run("RulesMissing", func(t *testing.T) {
		const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{"details":{}}]}]}}]}`

		var response ImageCheckResponse
		if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
			t.Fatalf("unmarshal image check response without rules: %v", err)
		}

		details := firstImageDetails(t, &response)
		if details.Rules != nil {
			t.Fatalf("missing rules should stay nil, got %#v", details.Rules)
		}
	})

	t.Run("DetailsMissing", func(t *testing.T) {
		const responseJSON = `{"result":[{"antispam":{"labels":[{"subLabels":[{}]}]}}]}`

		var response ImageCheckResponse
		if err := json.Unmarshal([]byte(responseJSON), &response); err != nil {
			t.Fatalf("unmarshal image check response without details: %v", err)
		}

		subLabel := firstImageSubLabel(t, &response)
		if subLabel.Details != nil {
			t.Fatalf("missing details should stay nil, got %#v", subLabel.Details)
		}
	})
}

func firstImageRule(t *testing.T, response *ImageCheckResponse) *ImageV5SubLabelRule {
	t.Helper()

	details := firstImageDetails(t, response)
	if len(details.Rules) != 1 {
		t.Fatalf("unexpected rules: %#v", details.Rules)
	}
	if details.Rules[0] == nil {
		t.Fatal("rule should not be nil")
	}
	return details.Rules[0]
}

func firstImageDetails(t *testing.T, response *ImageCheckResponse) *SubLabelDetails {
	t.Helper()

	subLabel := firstImageSubLabel(t, response)
	if subLabel.Details == nil {
		t.Fatal("details should not be nil")
	}
	return subLabel.Details
}

func firstImageSubLabel(t *testing.T, response *ImageCheckResponse) *ImageV5SubLabelDetail {
	t.Helper()

	if response.Result == nil || len(*response.Result) != 1 || (*response.Result)[0].Antispam == nil {
		t.Fatalf("unexpected result: %#v", response.Result)
	}
	labels := (*response.Result)[0].Antispam.Labels
	if labels == nil || len(*labels) != 1 || (*labels)[0].SubLabels == nil || len(*(*labels)[0].SubLabels) != 1 {
		t.Fatalf("unexpected image labels: %#v", labels)
	}
	return &(*(*labels)[0].SubLabels)[0]
}
