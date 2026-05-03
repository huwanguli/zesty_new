package assertx

import (
	"fmt"

	"Zest/internal/model"
)

type LengthEqualsHandler struct{}

func (h *LengthEqualsHandler) Name() string { return "length_equals" }

func (h *LengthEqualsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 2 {
		return newAssertError("length_equals", "", "2 args", len(args), "invalid args length")
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError("length_equals", "", "string key", args[0], "arg[0] must be string")
	}

	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("length_equals", key, "", nil, fmt.Sprintf("read key failed: %v", err))
	}

	want, err := toFloat(args[1])
	if err != nil {
		return newAssertError("length_equals", key, "number", args[1], "arg[1] must be number")
	}

	var l int
	switch v := actual.(type) {
	case string:
		l = len(v)
	case []interface{}:
		l = len(v)
	case map[string]interface{}:
		l = len(v)
	default:
		return newAssertError("length_equals", key, "support length type", actual, fmt.Sprintf("value type does not support length: %T", actual))
	}

	if float64(l) != want {
		return newAssertError("length_equals", key, want, float64(l), "length mismatch")
	}
	return nil
}

func init() { Register(&LengthEqualsHandler{}) }
