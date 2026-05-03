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

func LoadSuite(path string) (*model.TestSuite, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var ts model.TestSuite
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &ts); err != nil {
			return nil, fmt.Errorf("yaml unmarshal suite failed: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &ts); err != nil {
			return nil, fmt.Errorf("json unmarshal suite failed: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported file type: %s, (only .yaml/.yml/.json)", ext)
	}

	if len(ts.Cases) == 0 {
		return nil, fmt.Errorf("suite %s has no cases", ts.Name)
	}

	return &ts, nil
}
