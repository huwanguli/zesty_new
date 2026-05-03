package assertx

import (
	"fmt"
	"strings"

	"Zest/internal/model"
)

type NotContainsHandler struct{}

func (h *NotContainsHandler) Name() string { return "not_contains" }

func (h *NotContainsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 2 {
		return newAssertError("not_contains", "", "2 args", len(args), "invalid args length")
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError("not_contains", "", "2 args", len(args), "invalid args length")
	}
	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("not_contains", key, "", nil, fmt.Sprintf("read key failed: %v", err))
	}
	sub := fmt.Sprintf("%v", args[1])
	if strings.Contains(fmt.Sprintf("%v", actual), sub) {
		return newAssertError("not_contains", key, "value not contain "+sub, actual, "value contains forbidden substring")
	}
	return nil
}

func init() { Register(&NotContainsHandler{}) }
