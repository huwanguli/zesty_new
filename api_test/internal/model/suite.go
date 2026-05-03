package model

// TestSuite 多用例测试 (类似 CI/CD )
type TestSuite struct {
	Name     string   `yaml:"name" json:"name"`
	Cases    []string `yaml:"cases" json:"cases"`
	FailFast bool     `yaml:"fail_fast" json:"fail_fast"`
}
