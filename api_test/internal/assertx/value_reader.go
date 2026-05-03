package assertx

import (
	"fmt"
	"strconv"
	"strings"

	"Zest/internal/model"
)

func ReadValueByKey(key string, resp *model.GenericResponse) (interface{}, error) {
	switch {
	case key == "status_code":
		return resp.StatusCode, nil
	case key == "body":
		return string(resp.BodyRaw), nil
	case strings.HasPrefix(key, "body."):
		if resp.BodyJSON == nil {
			return nil, fmt.Errorf("body is not valid json, cannot read key: %s", key)
		}
		path := strings.TrimPrefix(key, "body.")
		v, ok := readJSONPathAny(resp.BodyJSON, path)
		if !ok {
			return nil, fmt.Errorf("json path not found: %s", key)
		}
		return v, nil
	default:
		return nil, fmt.Errorf("unsupported assert key: %s", key)
	}
}

func readJSONPathAny(root interface{}, path string) (interface{}, bool) {
	tokens, err := tokenizePath(path)
	if err != nil {
		return nil, false
	}

	cur := root
	for _, tk := range tokens {
		switch t := tk.(type) {
		case string:
			obj, ok := cur.(map[string]interface{})
			if !ok {
				return nil, false
			}
			v, ok := obj[t]
			if !ok {
				return nil, false
			}
			cur = v
		case int:
			arr, ok := cur.([]interface{})
			if !ok {
				return nil, false
			}
			if t < 0 || t >= len(arr) {
				return nil, false
			}
			cur = arr[t]
		default:
			return nil, false
		}
	}
	return cur, true
}

// tokenizePath 将 "a.b[0].c" 转为 tokens: ["a","b",0,"c"]
func tokenizePath(path string) ([]interface{}, error) {
	var tokens []interface{}
	i := 0
	for i < len(path) {
		// 读字段名（直到 . 或 [）
		start := i
		for i < len(path) && path[i] != '.' && path[i] != '[' {
			i++
		}
		if i > start {
			field := path[start:i]
			if field != "" {
				tokens = append(tokens, field)
			}
		}

		// 连续处理 [index]
		for i < len(path) && path[i] == '[' {
			j := i + 1
			for j < len(path) && path[j] != ']' {
				j++
			}
			if j >= len(path) || path[j] != ']' {
				return nil, fmt.Errorf("invalid bracket in path: %s", path)
			}

			idxStr := path[i+1 : j]
			idx, err := strconv.Atoi(idxStr)
			if err != nil {
				return nil, fmt.Errorf("invalid array index: %s", idxStr)
			}
			tokens = append(tokens, idx)
			i = j + 1
		}

		// 跳过点号
		if i < len(path) && path[i] == '.' {
			i++
		}
	}
	return tokens, nil
}
