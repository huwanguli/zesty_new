package model

// TestCase 用例的一个实体
type TestCase struct {
	// 用于 suite 中依赖编排的唯一标识
	ID string `yaml:"id" json:"id"`
	// 依赖的 case ID 列表
	Needs     []string               `yaml:"needs" json:"needs"`
	Name      string                 `yaml:"name" json:"name"`
	BaseURL   string                 `yaml:"base_url" json:"base_url"`
	Variables map[string]interface{} `yaml:"variables" json:"variables"` // 变量
	Request   GenericRequest         `yaml:"request" json:"request"`
	// 校验
	Validate []ValidationRule `yaml:"validate" json:"validate"`

	// extract: 从响应中提取变量，如：
	// extract：
	//		req_url: "body.url"
	Extract map[string]string `yaml:"extract" json:"extract"`
}

// ValidationRule 一条断言规则
// 采用单键映射承载
// - equals: ["status_code", 200]
// - contains: ["body", "origin"]
type ValidationRule map[string]interface{}
