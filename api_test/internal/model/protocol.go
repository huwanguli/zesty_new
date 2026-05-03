package model

// GenericRequest 协议无关的请求结构
// 先保留 HTTP 所需字段 todo 后续可扩展 protocol-specific 字段
type GenericRequest struct {
	Protocol string                 `yaml:"protocol" json:"protocol"` // http/grpc/db...  默认 http
	Method   string                 `yaml:"method" json:"method"`
	Path     string                 `yaml:"path" json:"path"`
	Headers  map[string]string      `yaml:"headers" json:"headers"`
	Body     map[string]interface{} `yaml:"body" json:"body"`
	BaseURL  string                 `yaml:"-" json:"-"` // 从 TestCase 注入
}

// GenericResponse 协议无关的上下文
type GenericResponse struct {
	StatusCode int                    `yaml:"statusCode" json:"statusCode"`
	Headers    map[string][]string    `yaml:"headers" json:"headers"`
	BodyRaw    []byte                 `yaml:"bodyRaw" json:"bodyRaw"`
	BodyJSON   map[string]interface{} `yaml:"bodyJson" json:"bodyJson"`
}
