package response

import (
	"encoding/json"
	"testing"
)

// TestVideoSolutionLlmEvidenceUnmarshal 解析回调中的 evidences.llm.videos 大模型证据
func TestVideoSolutionLlmEvidenceUnmarshal(t *testing.T) {
	jsonStr := `{"evidences":{"llm":{"videos":[{` +
		`"subLabel":"100001","explain":"命中说明","keyword":"关键词",` +
		`"isLlmCheck":true,"llmStatus":1}]}}}`

	var resp VideoSolutionAntispamCallbackV2Response
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if resp.Evidences == nil || resp.Evidences.Llm == nil {
		t.Fatal("evidences.llm is nil")
	}
	if resp.Evidences.Llm.Videos == nil || len(*resp.Evidences.Llm.Videos) != 1 {
		t.Fatalf("videos length mismatch: %+v", resp.Evidences.Llm.Videos)
	}

	unit := (*resp.Evidences.Llm.Videos)[0]
	if unit.SubLabel == nil || *unit.SubLabel != "100001" {
		t.Errorf("subLabel = %v, want 100001", unit.SubLabel)
	}
	if unit.Explain == nil || *unit.Explain != "命中说明" {
		t.Errorf("explain = %v, want 命中说明", unit.Explain)
	}
	if unit.Keyword == nil || *unit.Keyword != "关键词" {
		t.Errorf("keyword = %v, want 关键词", unit.Keyword)
	}
	if unit.IsLlmCheck == nil || !*unit.IsLlmCheck {
		t.Errorf("isLlmCheck = %v, want true", unit.IsLlmCheck)
	}
	if unit.LlmStatus == nil || *unit.LlmStatus != 1 {
		t.Errorf("llmStatus = %v, want 1", unit.LlmStatus)
	}
	if unit.LlmFailureReason != nil {
		t.Errorf("llmFailureReason = %v, want nil", unit.LlmFailureReason)
	}
}
