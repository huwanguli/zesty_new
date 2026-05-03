package assertx

import (
	"fmt"
	"strconv"

	"Zest/internal/model"
)

type GreaterThanHandler struct{}
type GreaterOrEqualsHandler struct{}
type LessThanHandler struct{}
type LessOrEqualsHandler struct{}

func (h *GreaterThanHandler) Name() string     { return "greater_than" }
func (h *GreaterOrEqualsHandler) Name() string { return "greater_or_equals" }
func (h *LessThanHandler) Name() string        { return "less_than" }
func (h *LessOrEqualsHandler) Name() string    { return "less_or_equals" }

func (h *GreaterThanHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	return compareNumber(args, resp, ">", h.Name())
}
func (h *GreaterOrEqualsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	return compareNumber(args, resp, ">=", h.Name())
}
func (h *LessThanHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	return compareNumber(args, resp, "<", h.Name())
}
func (h *LessOrEqualsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	return compareNumber(args, resp, "<=", h.Name())
}

func compareNumber(args []interface{}, resp *model.GenericResponse, op, rule string) error {
	if len(args) != 2 {
		return newAssertError(rule, "", "2 args", len(args), fmt.Sprintf("invalid args length"))
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError(rule, "", "string key", args[0], "arg[0] must be string key")
	}
	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError(rule, key, "", nil, fmt.Sprintf("read key failed: %v", err))
	}

	af, err := toFloat(actual)
	if err != nil {
		return newAssertError(rule, key, "number", actual, fmt.Sprintf("actual value is not number: %v", err))
	}
	wf, err := toFloat(args[1])
	if err != nil {
		return newAssertError(rule, key, "number", args[1], fmt.Sprintf("expected value is not number: %v", err))
	}

	pass := false
	switch op {
	case ">":
		pass = af > wf
	case ">=":
		pass = af >= wf
	case "<":
		pass = af < wf
	case "<=":
		pass = af <= wf
	}
	if !pass {
		return newAssertError(rule, key, fmt.Sprintf("%v %s %v", af, op, wf), af, "compare failed")
	}
	return nil
}

func toFloat(v interface{}) (float64, error) {
	switch x := v.(type) {
	case int:
		return float64(x), nil
	case int32:
		return float64(x), nil
	case int64:
		return float64(x), nil
	case float32:
		return float64(x), nil
	case float64:
		return x, nil
	case string:
		return strconv.ParseFloat(x, 64)
	default:
		return 0, fmt.Errorf("unsupported type: %T", v)
	}
}

func init() {
	Register(&GreaterThanHandler{})
	Register(&GreaterOrEqualsHandler{})
	Register(&LessThanHandler{})
	Register(&LessOrEqualsHandler{})
}
