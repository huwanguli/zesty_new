package assertx

import (
	"fmt"
	"regexp"

	"Zest/internal/model"
)

type RegexMatchHandler struct{}

func (h *RegexMatchHandler) Name() string { return "regex_match" }

func (h *RegexMatchHandler) Assert(args []interface{}, resp *model.GenericResponse) error {
	if len(args) != 2 {
		return newAssertError("regex_match", "", "2 args", len(args), "invalid args length")
	}
	key, ok := args[0].(string)
	if !ok {
		return newAssertError("regex_match", "", "string key", args[0], "arg[0] must be string")
	}
	pattern, ok := args[1].(string)
	if !ok {
		return newAssertError("regex_match", key, "string regex", args[1], "arg[1] must be string regex")
	}
	actual, err := ReadValueByKey(key, resp)
	if err != nil {
		return newAssertError("regex_match", key, "", nil, fmt.Sprintf("read key failed: %v", err))
	}
	matched, err := regexp.MatchString(pattern, fmt.Sprintf("%v", actual))
	if err != nil {
		return newAssertError("regex_match", key, "", actual, fmt.Sprintf("invalid regex: %v", err))
	}
	if !matched {
		return newAssertError("regex_match", key, "match regex "+pattern, actual, "value does not match regex")
	}
	return nil
}

func init() { Register(&RegexMatchHandler{}) }
