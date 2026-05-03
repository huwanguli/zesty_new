package assertx

import (
	"Zest/internal/model"
)

type NotExistsHandler struct{}

func (h *NotExistsHandler) Name() string { return "not_exists" }

func (h *NotExistsHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 1 {
		return newAssertError("not_exists", "", "1 arg", len(args), "invalid args length")
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError("not_exists", "", "string key", args[0], "arg[0] must be string")
	}
	_, err := ReadValueByKey(key, resp)
	if err == nil {
		return newAssertError("not_exists", key, "key not exists", key, "key exists but expected not exists")
	}
	return nil
}

func init() { Register(&NotExistsHandler{}) }
