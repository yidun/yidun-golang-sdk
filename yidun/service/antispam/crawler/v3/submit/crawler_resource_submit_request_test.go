package submit

import (
	"strings"
	"testing"
)

func TestCrawlerResourceSubmitV3RequestUrlLength(t *testing.T) {
	request := NewCrawlerResourceV3SubmitRequest()
	request.SetCheckFlags([]int{1})

	request.SetUrl(strings.Repeat("a", 10000))
	if err := request.ValidateParam(); err != nil {
		t.Fatalf("url with 10000 characters should pass validation, got: %v", err)
	}

	request.SetUrl(strings.Repeat("a", 10001))
	if err := request.ValidateParam(); err == nil {
		t.Fatal("url with 10001 characters should fail validation")
	}
}
