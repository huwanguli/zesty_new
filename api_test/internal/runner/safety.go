package runner

import "Zest/internal/model"

// 放在文件内任意合适位置
func cloneMap(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return map[string]interface{}{}
	}
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneCase(tc *model.TestCase) *model.TestCase {
	cp := *tc // 浅拷贝结构体
	cp.Variables = cloneMap(tc.Variables)
	cp.Extract = cloneMapString(tc.Extract)
	cp.Request.Headers = cloneMapString(tc.Request.Headers)
	if tc.Request.Body != nil {
		cp.Request.Body = cloneAnyMap(tc.Request.Body)
	}
	return &cp
}

func cloneMapString(src map[string]string) map[string]string {
	if src == nil {
		return map[string]string{}
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneAnyMap(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return map[string]interface{}{}
	}
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = v // 先浅拷贝足够；后续可做深拷贝
	}
	return dst
}
