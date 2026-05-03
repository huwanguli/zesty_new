package executor

import (
	"fmt"
	"strings"
)

func GetExecutor(protocol string) (Executor, error) {
	p := strings.TrimSpace(strings.ToLower(protocol))
	// 默认为 http
	if p == "" {
		p = "http"
	}

	switch p {
	case "http":
		return NewHTTPExecutor(), nil
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", p)
	}
}
