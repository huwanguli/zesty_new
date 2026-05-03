package executor

import (
	"Zest/internal/model"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type HTTPExecutor struct {
	client *http.Client
}

func NewHTTPExecutor() *HTTPExecutor {
	return &HTTPExecutor{
		client: &http.Client{},
	}
}

func (e *HTTPExecutor) Name() string {
	return "http"
}
func (e *HTTPExecutor) Execute(req model.GenericRequest) (*model.GenericResponse, error) {
	base := strings.TrimRight(req.BaseURL, "/")
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + base
	}
	url := base + req.Path

	var bodyReader io.Reader
	if req.Body != nil {
		b, _ := json.Marshal(req.Body)
		bodyReader = bytes.NewBuffer(b)
	}

	httpReq, err := http.NewRequest(req.Method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := e.client.Do(httpReq)
	if err != nil {
		return nil, err
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(resp.Body)

	raw, _ := io.ReadAll(resp.Body)

	var bodyJSON map[string]interface{}
	_ = json.Unmarshal(raw, &bodyJSON)

	return &model.GenericResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		BodyRaw:    raw,
		BodyJSON:   bodyJSON,
	}, nil
}
