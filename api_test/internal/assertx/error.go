package assertx

import "fmt"

type AssertError struct {
	Rule     string
	Key      string
	Expected interface{}
	Actual   interface{}
	Message  string
}

func (e *AssertError) Error() string {
	return fmt.Sprintf(
		"rule=%s key=%s expected=%v actual=%v msg=%s",
		e.Rule, e.Key, e.Expected, e.Actual, e.Message,
	)
}

func newAssertError(rule, key string, expected, actual interface{}, msg string) error {
	return &AssertError{
		Rule:     rule,
		Key:      key,
		Expected: expected,
		Actual:   actual,
		Message:  msg,
	}
}
