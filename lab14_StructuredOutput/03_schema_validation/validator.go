package main

// validateJSON 对 JSON 字符串执行基本 Schema 校验。
// 真实项目建议使用 gojsonschema 等专业库，此处实现覆盖了常见校验规则。

import (
	"encoding/json"
	"fmt"
)

func validateJSON(jsonStr, schemaStr string) []string {
	var errs []string

	var data map[string]any
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return []string{fmt.Sprintf("JSON 解析失败: %v", err)}
	}

	var schemaObj map[string]any
	json.Unmarshal([]byte(schemaStr), &schemaObj)

	props, _ := schemaObj["properties"].(map[string]any)
	required, _ := schemaObj["required"].([]any)

	for _, req := range required {
		key := fmt.Sprintf("%v", req)
		if _, exists := data[key]; !exists {
			errs = append(errs, fmt.Sprintf("缺少必须字段: %s", key))
		} else if data[key] == nil {
			errs = append(errs, fmt.Sprintf("字段值为空: %s", key))
		}
	}

	for key, val := range data {
		prop, ok := props[key].(map[string]any)
		if !ok {
			continue
		}
		switch prop["type"] {
		case "integer":
			v, ok := val.(float64)
			if !ok {
				errs = append(errs, fmt.Sprintf("%s 应为整数，得到 %T: %v", key, val, val))
				continue
			}
			if v != float64(int(v)) {
				errs = append(errs, fmt.Sprintf("%s 应为整数，得到小数: %v", key, v))
			}
			if min, ok := prop["minimum"]; ok && int(v) < int(min.(float64)) {
				errs = append(errs, fmt.Sprintf("%s 最小值 %v，得到 %v", key, min, v))
			}
			if max, ok := prop["maximum"]; ok && int(v) > int(max.(float64)) {
				errs = append(errs, fmt.Sprintf("%s 最大值 %v，得到 %v", key, max, v))
			}
		case "number":
			if _, ok := val.(float64); !ok {
				errs = append(errs, fmt.Sprintf("%s 应为数字", key))
			}
		case "string":
			s, ok := val.(string)
			if !ok {
				errs = append(errs, fmt.Sprintf("%s 应为字符串", key))
			} else if minLen, ok := prop["minLength"]; ok && len(s) < int(minLen.(float64)) {
				errs = append(errs, fmt.Sprintf("%s 长度不足，最少 %v 字符", key, minLen))
			}
		case "array":
			arr, ok := val.([]any)
			if !ok {
				errs = append(errs, fmt.Sprintf("%s 应为数组", key))
			} else if items, ok := prop["items"].(map[string]any); ok {
				itemRequired, _ := items["required"].([]any)
				for i, item := range arr {
					obj, ok := item.(map[string]any)
					if !ok {
						errs = append(errs, fmt.Sprintf("%s[%d] 应为对象", key, i))
						continue
					}
					for _, req := range itemRequired {
						r := fmt.Sprintf("%v", req)
						if _, exists := obj[r]; !exists {
							errs = append(errs, fmt.Sprintf("%s[%d] 缺少字段 %s", key, i, r))
						}
					}
				}
			}
		}
	}

	return errs
}
