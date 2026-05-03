package finder

import (
	"Zest/internal/loader"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// 支持目录扫描
// 仅支持 case suite 不执行

func FindCaseFiles(dir string) ([]string, error) {
	out := make([]string, 0)

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".yaml" && ext != ".yml" && ext != ".json" {
			return nil
		}

		// 跳过 suite 文件
		if ts, e := loader.LoadSuite(path); e == nil && len(ts.Cases) > 0 {
			return nil
		}

		// 保留可加载的 case 文件
		if _, e := loader.LoadCase(path); e == nil {
			out = append(out, path)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// 固定顺序
	sort.Strings(out)
	return out, nil
}
