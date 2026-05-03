package assertx

import (
	"testing"

	"Zest/internal/model"
)

func mockResp() *model.GenericResponse {
	return &model.GenericResponse{
		StatusCode: 200,
		BodyRaw:    []byte(`{"url":"https://httpbin.org/get","origin":"1.2.3.4","message":"request success","count":3}`),
		BodyJSON: map[string]interface{}{
			"url":     "https://httpbin.org/get",
			"origin":  "1.2.3.4",
			"message": "request success",
			"count":   float64(3), // json number
		},
	}
}

func TestExistsVsContains(t *testing.T) {
	resp := mockResp()

	// exists: 只要求 key 可读
	if err := AssertRules([]model.ValidationRule{
		{"exists": []interface{}{"body.message"}},
	}, resp); err != nil {
		t.Fatalf("exists should pass, got err=%v", err)
	}

	// contains: 要求值包含子串
	if err := AssertRules([]model.ValidationRule{
		{"contains": []interface{}{"body.message", "success"}},
	}, resp); err != nil {
		t.Fatalf("contains should pass, got err=%v", err)
	}

	// exists 通过，但 contains 失败（体现区别）
	if err := AssertRules([]model.ValidationRule{
		{"exists": []interface{}{"body.message"}},
		{"contains": []interface{}{"body.message", "failed"}},
	}, resp); err == nil {
		t.Fatalf("contains should fail when substring not present")
	}
}

func TestMultipleSameRule(t *testing.T) {
	resp := mockResp()

	err := AssertRules([]model.ValidationRule{
		{"equals": []interface{}{"status_code", 200}},
		{"equals": []interface{}{"body.url", "https://httpbin.org/get"}},
		{"contains": []interface{}{"body", "origin"}},
		{"contains": []interface{}{"body.message", "success"}},
	}, resp)

	if err != nil {
		t.Fatalf("multiple same rules should pass, err=%v", err)
	}
}

func TestUnknownRule(t *testing.T) {
	resp := mockResp()

	err := AssertRules([]model.ValidationRule{
		{"unknown_rule": []interface{}{"status_code", 200}},
	}, resp)

	if err == nil {
		t.Fatalf("unknown rule should fail")
	}
}

func TestNotExists(t *testing.T) {
	resp := mockResp()

	if err := AssertRules([]model.ValidationRule{
		{"not_exists": []interface{}{"body.not_here"}},
	}, resp); err != nil {
		t.Fatalf("not_exists should pass, err=%v", err)
	}

	if err := AssertRules([]model.ValidationRule{
		{"not_exists": []interface{}{"body.url"}},
	}, resp); err == nil {
		t.Fatalf("not_exists should fail when key exists")
	}
}

func TestRegexAndCompare(t *testing.T) {
	resp := mockResp()

	err := AssertRules([]model.ValidationRule{
		{"regex_match": []interface{}{"body.url", "^https://httpbin\\.org/get$"}},
		{"greater_or_equals": []interface{}{"status_code", 200}},
		{"less_than": []interface{}{"status_code", 300}},
	}, resp)

	if err != nil {
		t.Fatalf("regex/compare should pass, err=%v", err)
	}
}
