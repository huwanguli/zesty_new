package assertx

import (
	"fmt"
	"strings"

	"Zest/internal/model"
)

type ContainsHandler struct{}

func (h *ContainsHandler) Name() string { return "contains" }

func (h *ContainsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 2 {
		return newAssertError("contains", "", "2 args", len(args), "invalid args length")
	}

	key, ok := args[0].(string)
	if !ok {
		return newAssertError("contains", "", "string key", args[0], "arg[0] must be string")
	}

	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("contains", key, args[1], nil, fmt.Sprintf("read key failed: %v", err))
	}

	sub := fmt.Sprintf("%v", args[1])
	if !strings.Contains(fmt.Sprintf("%v", actual), sub) {
		return newAssertError("contains", key, sub, actual, fmt.Sprintf("actual does not contain %v", sub))
	}
	return nil
}

func init() {
	Register(&ContainsHandler{})
}
