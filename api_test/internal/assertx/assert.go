package assertx

import (
	"fmt"
	"strings"

	"Zest/internal/model"
)

func AssertRules(rules []model.ValidationRule, resp *model.GenericResponse) error {
	for i, r := range rules {
		if len(r) != 1 {
			return fmt.Errorf("validate[%d]: each rule must have exactly one operator, got %d", i, len(r))
		}

		var op string
		var raw interface{}
		for k, v := range r {
			op = strings.ToLower(strings.TrimSpace(k))
			raw = v
		}

		args, err := normalizeArgs(raw)
		if err != nil {
			return fmt.Errorf("validate[%d] %s args invalid: %w", i, op, err)
		}

		h, ok := Get(op)
		if !ok {
			return fmt.Errorf("validate[%d]: unknown rule: %s", i, op)
		}

		if err := h.Assert(args, resp); err != nil {
			return fmt.Errorf("validate[%d]: %w", i, err)
		}
	}
	return nil
}

func normalizeArgs(raw interface{}) ([]interface{}, error) {
	switch v := raw.(type) {
	case []interface{}:
		return v, nil
	case nil:
		return nil, fmt.Errorf("args is nil")
	default:
		// 允许写成 - exists: "body.user.id" 这种单参数风格
		return []interface{}{v}, nil
	}
}
