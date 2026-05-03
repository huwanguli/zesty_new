package loader

import (
	"Zest/internal/model"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func LoadCase(path string) (*model.TestCase, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var tc model.TestCase
	ext := strings.ToLower(filepath.Ext(path))

	// 根据不同文件类型读取
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &tc); err != nil {
			return nil, fmt.Errorf("yaml.Unmarshal failed: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &tc); err != nil {
			return nil, fmt.Errorf("json.Unmarshal failed: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported file type: %s, (only .yaml/.yml/.json)", ext)
	}

	return &tc, nil
}
