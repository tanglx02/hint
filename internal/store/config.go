package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// 分类登记在 data/categories.json。为了不破坏用户自己写在里面的说明字段，
// 这里用 map 方式读写，只动 categories 数组。

// MaxCategoryOrder 返回现有分类里最大的 order。
func MaxCategoryOrder(root string) int {
	list := readCategoryList(root)
	max := 0
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if n, ok := toInt(m["order"]); ok && n > max {
			max = n
		}
	}
	return max
}

// AddCategory 往 categories.json 里追加一个分类。已存在（同 id 或同名）时返回 created=false。
func AddCategory(root, id, name, desc string) (bool, error) {
	path := filepath.Join(root, "categories.json")
	doc := map[string]any{}
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &doc); err != nil {
			return false, fmt.Errorf("categories.json 格式有误：%w", err)
		}
	}
	list := readCategoryList(root)
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if fmt.Sprint(m["id"]) == id || fmt.Sprint(m["name"]) == name {
			return false, nil
		}
	}
	entry := map[string]any{
		"id":    id,
		"name":  name,
		"order": MaxCategoryOrder(root) + 10,
	}
	if desc != "" {
		entry["desc"] = desc
	}
	doc["categories"] = append(list, entry)
	if _, ok := doc["version"]; !ok {
		doc["version"] = 1
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return false, err
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func readCategoryList(root string) []any {
	b, err := os.ReadFile(filepath.Join(root, "categories.json"))
	if err != nil {
		return nil
	}
	var doc map[string]any
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	list, _ := doc["categories"].([]any)
	return list
}

func toInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case json.Number:
		i, err := n.Int64()
		return int(i), err == nil
	}
	return 0, false
}
