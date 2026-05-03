package assertx

import (
	"fmt"

	"Zest/internal/model"
)

type NotInHandler struct{}

func (h *NotInHandler) Name() string { return "not_in" }

func (h *NotInHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 2 {
		return newAssertError("not_in", "", "2 args: key, candidates[]", len(args), "invalid args length")
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError("not_in", "", "string key", args[0], "arg[0] must be string")
	}
	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("not_in", key, "", nil, fmt.Sprintf("read key failed: %v", err))
	}
	candidates, ok := args[1].([]interface{})
	if !ok {
		return newAssertError("not_in", key, "array candidates", args[1], "arg[1] must be array")
	}
	a := fmt.Sprintf("%v", actual)
	for _, c := range candidates {
		if a == fmt.Sprintf("%v", c) {
			return newAssertError("not_in", key, "value not in "+fmt.Sprintf("%v", candidates), actual, "value is in forbidden candidates")
		}
	}
	return nil
}

func init() { Register(&NotInHandler{}) }
