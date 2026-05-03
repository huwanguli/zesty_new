package assertx

import (
	"fmt"

	"Zest/internal/model"
)

type ExistsHandler struct{}

func (h *ExistsHandler) Name() string { return "exists" }

func (h *ExistsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 1 {
		return newAssertError("exists", "", "2 args", len(args), "invalid args length")
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError("exists", "", "string key", args[0], "arg[0] must be string")
	}
	_, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("exists", key, nil, nil, fmt.Sprintf("key=%s does not exist", key))
	}
	return nil
}

func init() { Register(&ExistsHandler{}) }
