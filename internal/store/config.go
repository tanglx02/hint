package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// 分类登记在 data/categories.json。为了不破坏用户自己写在里面的说明字段，
// 这里用 map 方式读写，只动 categories 数组和其中的已知键。

// MaxCategoryOrder 返回现有分类里最大的 order。
func MaxCategoryOrder(root string) int {
	list := readCategoryList(root)
	max := 0
	for _, it := range list {
		if m, ok := it.(map[string]any); ok {
			if n, ok := toInt(m["order"]); ok && n > max {
				max = n
			}
		}
	}
	return max
}

// AddCategory 往 categories.json 里追加一个分类。已存在（同 id 或同名）时返回 created=false。
func AddCategory(root, id, name, desc string) (bool, error) {
	doc, list, err := loadCategoryDoc(root)
	if err != nil {
		return false, err
	}
	for _, it := range list {
		if m, ok := it.(map[string]any); ok {
			if fmt.Sprint(m["id"]) == id || fmt.Sprint(m["name"]) == name {
				return false, nil
			}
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
	return true, writeCategories(root, doc, append(list, entry))
}

// UpdateCategory 改已登记分类的显示名/说明/排序。目录名（id）保持不变，
// 因为它对应磁盘目录和已有条目的路径，改名要走移动流程。
func UpdateCategory(root, id, name, desc string, order int) (bool, error) {
	doc, list, err := loadCategoryDoc(root)
	if err != nil {
		return false, err
	}
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok || fmt.Sprint(m["id"]) != id {
			continue
		}
		m["name"] = name
		m["order"] = order
		if desc == "" {
			delete(m, "desc")
		} else {
			m["desc"] = desc
		}
		return true, writeCategories(root, doc, list)
	}
	return false, nil
}

// DeleteCategory 从登记里移除一个分类。不删磁盘上的任何东西，
// 文件清理由调用方决定（可能要先确认条目怎么处理）。
func DeleteCategory(root, id string) (bool, error) {
	doc, list, err := loadCategoryDoc(root)
	if err != nil {
		return false, err
	}
	out := make([]any, 0, len(list))
	found := false
	for _, it := range list {
		if m, ok := it.(map[string]any); ok && fmt.Sprint(m["id"]) == id {
			found = true
			continue
		}
		out = append(out, it)
	}
	if !found {
		return false, nil
	}
	return true, writeCategories(root, doc, out)
}

// UpdateCategoryDirMeta 同步分类目录里的 category.json（老格式）。
// 存在才写，保留用户自己加的字段，避免改了登记里的描述却还显示旧值。
func UpdateCategoryDirMeta(root, id, name, desc string, order int) error {
	path := filepath.Join(root, id, "category.json")
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	doc := map[string]any{}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil // 用户自己写坏了，别跟着覆盖
	}
	doc["name"] = name
	doc["order"] = order
	if desc == "" {
		delete(doc, "desc")
	} else {
		doc["desc"] = desc
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(out, '\n'), 0o644)
}

// UpdateCategoryDirOrder 只同步老格式 category.json 里的 order，保留其他字段。
func UpdateCategoryDirOrder(root, id string, order int) error {
	path := filepath.Join(root, id, "category.json")
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	doc := map[string]any{}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil
	}
	doc["order"] = order
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(out, '\n'), 0o644)
}

// ReorderCategories 按 ids 给出的顺序重排分类（order 依次写成 10、20…）。
// 没列进 ids 的分类保持相对顺序排在后面，避免遗漏时丢失分类。
func ReorderCategories(root string, ids []string) error {
	doc, list, err := loadCategoryDoc(root)
	if err != nil {
		return err
	}
	idx := make(map[string]int, len(ids))
	for i, id := range ids {
		idx[id] = i
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, oka := list[i].(map[string]any)
		b, okb := list[j].(map[string]any)
		if !oka || !okb {
			return false
		}
		ai, ain := idx[fmt.Sprint(a["id"])]
		bi, bin := idx[fmt.Sprint(b["id"])]
		if ain && bin {
			return ai < bi
		}
		if ain != bin {
			return ain
		}
		oa, _ := toInt(a["order"])
		ob, _ := toInt(b["order"])
		return oa < ob
	})
	for i, it := range list {
		if m, ok := it.(map[string]any); ok {
			m["order"] = (i + 1) * 10
		}
	}
	return writeCategories(root, doc, list)
}

func loadCategoryDoc(root string) (map[string]any, []any, error) {
	doc := map[string]any{}
	path := filepath.Join(root, "categories.json")
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return doc, nil, nil
		}
		return nil, nil, err
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, nil, fmt.Errorf("categories.json 格式有误：%w", err)
	}
	list, _ := doc["categories"].([]any)
	return doc, list, nil
}

func writeCategories(root string, doc map[string]any, list []any) error {
	doc["categories"] = list
	if _, ok := doc["version"]; !ok {
		doc["version"] = 1
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "categories.json"), append(b, '\n'), 0o644)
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
