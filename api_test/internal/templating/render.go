package templating

import (
	"fmt"
	"regexp"
)

// 匹配 ${var_name}
var varPattern = regexp.MustCompile(`\$\{([a-zA-Z_][a-zA-Z0-9_]*)}`)

// RenderString 将字符串中的 ${var} 替换为 variables[var] 的值
func RenderString(input string, variables map[string]interface{}) (string, error) {
	if variables == nil {
		return input, nil
	}

	result := varPattern.ReplaceAllStringFunc(input, func(token string) string {
		// token 形如 ${name}
		matches := varPattern.FindStringSubmatch(token)
		if len(matches) != 2 {
			return token
		}

		key := matches[1]
		val, ok := variables[key]
		if !ok {
			// 先保留原 token， 最后统一检查是否仍有未替换项
			return token
		}
		return fmt.Sprintf("%v", val)
	})

	// 如果还有 ${...} 说明有变量没找到
	if varPattern.MatchString(result) {
		return "", fmt.Errorf("unresolved variable in string: %s", result)
	}
	return result, nil
}

// RenderAny 递归渲染任意 JSON/YAML 结构
// 支持：string / map[string]interface{} / []interface{} / 其他基础类型
func RenderAny(v interface{}, variables map[string]interface{}) (interface{}, error) {
	switch val := v.(type) {
	case string:
		return RenderString(val, variables)
	case map[string]interface{}:
		out := make(map[string]interface{}, len(val))
		for k, item := range val {
			r, err := RenderAny(item, variables)
			if err != nil {
				return nil, err
			}
			out[k] = r
		}
		return out, nil

	case []interface{}:
		out := make([]interface{}, 0, len(val))
		for _, item := range val {
			r, err := RenderAny(item, variables)
			if err != nil {
				return nil, err
			}
			out = append(out, r)
		}
		return out, nil
	default:
		// 数字、bool、nil 等原样返回
		return val, nil
	}

}
