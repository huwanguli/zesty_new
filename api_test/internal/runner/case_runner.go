package runner

import (
	"Zest/internal/assertx"
	"Zest/internal/executor"
	"Zest/internal/model"
	"Zest/internal/templating"
	"Zest/internal/zerr"
	"time"
)

type CaseStatus string

const (
	CasePassed  CaseStatus = "passed"
	CaseFailed  CaseStatus = "failed"
	CaseSkipped CaseStatus = "skipped"
)

type CaseResult struct {
	Status    CaseStatus
	Passed    bool
	ErrorCode string
	Error     string
	Extracts  map[string]interface{} // 本 case 提取出来的变量
	// 全流程
	TotalDurationMs int64 `json:"total_duration_ms,omitempty"`
	// 仅请求
	RequestDurationMs int64 `json:"request_duration_ms,omitempty"`
	// 响应快照（失败时用于调试）
	StatusCode int                    `json:"status_code,omitempty"`
	RespBody   map[string]interface{} `json:"resp_body,omitempty"`
	RespRaw    string                 `json:"resp_raw,omitempty"`
}

func RunCase(tc *model.TestCase) CaseResult {
	var start time.Time
	if isTimingEnabled() {
		start = time.Now()
	}
	// 渲染 Path
	renderedPath, err := templating.RenderString(tc.Request.Path, tc.Variables)
	if err != nil {
		return CaseResult{
			Status:    CaseFailed,
			Passed:    false,
			ErrorCode: string(zerr.ConfigError),
			Error:     err.Error(),
		}
	}
	// 渲染 headers
	renderedHeaders := make(map[string]string, len(tc.Request.Headers))
	for k, v := range tc.Request.Headers {
		rv, err := templating.RenderString(v, tc.Variables)
		if err != nil {
			return CaseResult{
				Status:    CaseFailed,
				Passed:    false,
				ErrorCode: string(zerr.ConfigError),
				Error:     err.Error(),
			}
		}
		renderedHeaders[k] = rv
	}

	// 渲染 body (递归)
	renderedAnyBody, err := templating.RenderAny(tc.Request.Body, tc.Variables)
	if err != nil {
		return CaseResult{
			Status:    CaseFailed,
			Passed:    false,
			ErrorCode: string(zerr.ConfigError),
			Error:     err.Error(),
		}
	}
	renderedBody, ok := renderedAnyBody.(map[string]interface{})
	if !ok && tc.Request.Body != nil {
		return CaseResult{
			Status:    CaseFailed,
			ErrorCode: string(zerr.ConfigError),
			Passed:    false,
			Error:     "rendered body is not object",
		}
	}

	req := tc.Request
	req.Path = renderedPath
	req.Headers = renderedHeaders
	req.Body = renderedBody
	req.BaseURL = tc.BaseURL

	exec, err := executor.GetExecutor(req.Protocol)
	if err != nil {
		return CaseResult{
			Status:    CaseFailed,
			Passed:    false,
			ErrorCode: string(zerr.RuntimeError),
			Error:     err.Error(),
		}
	}

	resp, err := exec.Execute(req)
	if err != nil {
		return CaseResult{
			Status:    CaseFailed,
			Passed:    false,
			ErrorCode: string(zerr.RuntimeError),
			Error:     err.Error(),
		}
	}

	// 执行断言
	if err := assertx.AssertRules(tc.Validate, resp); err != nil {
		return CaseResult{
			Status:    CaseFailed,
			Passed:    false,
			Error:     err.Error(),
			ErrorCode: string(zerr.RuntimeError),
			StatusCode: resp.StatusCode,
			RespBody:   resp.BodyJSON,
			RespRaw:    string(resp.BodyRaw),
		}
	}

	// 执行extract
	extracts := map[string]interface{}{}
	for varName, expr := range tc.Extract {
		v, err := assertx.ReadValueByKey(expr, resp)
		if err != nil {
			return CaseResult{
				Status:    CaseFailed,
				Passed:    false,
				ErrorCode: string(zerr.RuntimeError),
				Error:     "extract failed: " + err.Error(),
				StatusCode: resp.StatusCode,
				RespBody:   resp.BodyJSON,
				RespRaw:    string(resp.BodyRaw),
			}
		}
		extracts[varName] = v
	}

	cr := CaseResult{
		Status:    CasePassed,
		Passed:    true,
		ErrorCode: "",
		Error:     "",
		Extracts:  extracts,
		StatusCode: resp.StatusCode,
		RespBody:   resp.BodyJSON,
		RespRaw:    string(resp.BodyRaw),
	}

	if isTimingEnabled() {
		cr.TotalDurationMs = time.Since(start).Milliseconds()
	}

	return cr
}
