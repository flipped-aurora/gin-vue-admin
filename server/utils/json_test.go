package utils

import (
	"fmt"
	"testing"
)

func TestGetJSONKeys(t *testing.T) {
	var jsonStr = `
	{
		"Name": "test",
		"TableName": "test",
		"TemplateID": "test",
		"TemplateInfo": "test",
		"Limit": 0
}`
	keys, err := GetJSONKeys(jsonStr)
	if err != nil {
		t.Errorf("GetJSONKeys failed: %v", err)
		return
	}
	if len(keys) != 5 {
		t.Errorf("GetJSONKeys expected 5 keys, got %d", len(keys))
		return
	}
	if keys[0] != "Name" {
		t.Errorf("keys[0] expected %q, got %q", "Name", keys[0])
		return
	}
	if keys[1] != "TableName" {
		t.Errorf("keys[1] expected %q, got %q", "TableName", keys[1])
		return
	}
	if keys[2] != "TemplateID" {
		t.Errorf("keys[2] expected %q, got %q", "TemplateID", keys[2])
		return
	}
	if keys[3] != "TemplateInfo" {
		t.Errorf("keys[3] expected %q, got %q", "TemplateInfo", keys[3])
		return
	}
	if keys[4] != "Limit" {
		t.Errorf("keys[4] expected %q, got %q", "Limit", keys[4])
		return
	}

	fmt.Println(keys)
}

// 非对象 JSON 应返回错误，而不是空列 + nil error，
// 否则调用方会拼出 SELECT "" 这样的非法 SQL。
func TestGetJSONKeysRejectsNonObject(t *testing.T) {
	invalid := []string{`null`, `123`, `true`, `"str"`, `[1,2,3]`, `[]`}
	for _, input := range invalid {
		keys, err := GetJSONKeys(input)
		if err == nil {
			t.Errorf("GetJSONKeys(%q) expected an error, got keys=%v", input, keys)
		}
	}
}

// 空对象是合法的，应返回空列且无错误。
func TestGetJSONKeysEmptyObject(t *testing.T) {
	keys, err := GetJSONKeys(`{}`)
	if err != nil {
		t.Fatalf("GetJSONKeys({}) unexpected error: %v", err)
	}
	if len(keys) != 0 {
		t.Errorf("GetJSONKeys({}) expected no keys, got %v", keys)
	}
}
