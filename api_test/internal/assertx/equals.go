package assertx

import (
	"fmt"

	"Zest/internal/model"
)

type EqualsHandler struct{}

func (h *EqualsHandler) Name() string { return "equals" }

func (h *EqualsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 2 {
		return newAssertError("equals", "", "2 args", len(args), "invalid args length")
	}

	key, ok := args[0].(string)
	if !ok {
		return newAssertError("equals", "", "string key", args[0], "arg[0] must be string")
	}

	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("equals", key, args[1], nil, fmt.Sprintf("read key failed: %v", err))
	}

	want := args[1]
	if fmt.Sprintf("%v", actual) != fmt.Sprintf("%v", want) {
		return newAssertError("equals", key, want, actual, "value not equal")
	}
	return nil
}

func init() {
	Register(&EqualsHandler{})
}
