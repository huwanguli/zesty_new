package assertx

import (
	"fmt"

	"Zest/internal/model"
)

type InHandler struct{}

func (h *InHandler) Name() string { return "in" }

func (h *InHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 2 {
		return newAssertError("in", "", "2 args: key, candidates[]", len(args), "invalid args length")
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError("in", "", "string key", args[0], "arg[0] must be string")
	}
	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("in", key, "", nil, fmt.Sprintf("read key failed: %v", err))
	}
	candidates, ok := args[1].([]interface{})
	if !ok {
		return newAssertError("in", key, "array candidates", args[1], "arg[1] must be array")
	}
	a := fmt.Sprintf("%v", actual)
	for _, c := range candidates {
		if a == fmt.Sprintf("%v", c) {
			return nil
		}
	}
	return newAssertError("in", key, candidates, actual, "value not in candidates")
}

func init() { Register(&InHandler{}) }
