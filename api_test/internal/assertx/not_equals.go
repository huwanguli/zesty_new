package assertx

import (
	"fmt"

	"Zest/internal/model"
)

type NotEqualsHandler struct{}

func (h *NotEqualsHandler) Name() string { return "not_equals" }

func (h *NotEqualsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 2 {
		return newAssertError("not_equals", "", "2 args", len(args), "invalid args length")
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError("not_equals", "", "string key", args[0], "arg[0] must be string")
	}
	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("not_equals", key, "", nil, fmt.Sprintf("read key failed: %v", err))
	}
	want := args[1]
	if fmt.Sprintf("%v", actual) == fmt.Sprintf("%v", want) {
		return newAssertError("not_equals", key, "value not equal "+fmt.Sprintf("%v", want), actual, "value equals forbidden value")
	}
	return nil
}

func init() { Register(&NotEqualsHandler{}) }
