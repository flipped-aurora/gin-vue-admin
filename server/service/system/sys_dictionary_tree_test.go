package system

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupDictionaryDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "gva.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&system.SysDictionary{}, &system.SysDictionaryDetail{}); err != nil {
		t.Fatal(err)
	}
	old := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() {
		global.GVA_DB = old
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
}

// createRegionDictionary 创建三级字典，子项的sort小于父级，保证导出时子项排在父级之前
func createRegionDictionary(t *testing.T) system.SysDictionary {
	t.Helper()
	dict := system.SysDictionary{Name: "地区", Type: "region"}
	if err := global.GVA_DB.Create(&dict).Error; err != nil {
		t.Fatal(err)
	}
	add := func(label string, sort int, parentID *uint) *uint {
		detail := system.SysDictionaryDetail{Label: label, Value: label, Sort: sort, SysDictionaryID: int(dict.ID), ParentID: parentID}
		if err := DictionaryDetailServiceApp.CreateSysDictionaryDetail(detail); err != nil {
			t.Fatal(err)
		}
		if err := global.GVA_DB.Where("value = ?", label).First(&detail).Error; err != nil {
			t.Fatal(err)
		}
		return &detail.ID
	}
	zhejiang := add("浙江省", 3, nil)
	hangzhou := add("杭州市", 2, zhejiang)
	add("西湖区", 1, hangzhou)
	return dict
}

func deleteDictionary(t *testing.T, dict system.SysDictionary) {
	t.Helper()
	if err := DictionaryServiceApp.DeleteSysDictionary(dict); err != nil {
		t.Fatal(err)
	}
}

// assertRegionTree 校验层级完整，且level和path指向新创建的父级
func assertRegionTree(t *testing.T) {
	t.Helper()
	nodes, err := DictionaryDetailServiceApp.GetDictionaryTreeListByType("region")
	if err != nil {
		t.Fatal(err)
	}
	path := ""
	for level, label := range []string{"浙江省", "杭州市", "西湖区"} {
		if len(nodes) != 1 || nodes[0].Label != label {
			t.Fatalf("level %d: got %d nodes %+v, want only %s", level, len(nodes), nodes, label)
		}
		if nodes[0].Level != level || nodes[0].Path != path {
			t.Fatalf("%s: level = %d, path = %q, want %d, %q", label, nodes[0].Level, nodes[0].Path, level, path)
		}
		if path != "" {
			path += ","
		}
		path += fmt.Sprint(nodes[0].ID)
		nodes = nodes[0].Children
	}
}

func TestExportImportSysDictionaryKeepsTree(t *testing.T) {
	setupDictionaryDB(t)
	dict := createRegionDictionary(t)

	exported, err := DictionaryServiceApp.ExportSysDictionary(dict.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(exported)
	if err != nil {
		t.Fatal(err)
	}

	deleteDictionary(t, dict)
	if err = DictionaryServiceApp.ImportSysDictionary(string(data)); err != nil {
		t.Fatal(err)
	}
	assertRegionTree(t)
}

func TestImportDictionariesKeepsTree(t *testing.T) {
	setupDictionaryDB(t)
	dict := createRegionDictionary(t)

	dictionaries, err := new(SysVersionService).GetDictionariesByIds(t.Context(), []uint{dict.ID})
	if err != nil {
		t.Fatal(err)
	}
	dictionaries[0].SysDictionaryDetails = DictionaryDetailServiceApp.BuildDetailTree(dictionaries[0].SysDictionaryDetails)

	deleteDictionary(t, dict)
	if err = new(SysVersionService).ImportDictionaries(dictionaries); err != nil {
		t.Fatal(err)
	}
	assertRegionTree(t)
}

func TestImportSysDictionaryWithoutIDs(t *testing.T) {
	setupDictionaryDB(t)
	// 旧版本导出的文件没有ID和parentID，只能作为顶级项导入
	err := DictionaryServiceApp.ImportSysDictionary(`{"name":"性别","type":"gender","sysDictionaryDetails":[
		{"label":"男","value":"1","sort":1},{"label":"女","value":"2","sort":2},{"label":"","value":"3"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	nodes, err := DictionaryDetailServiceApp.GetDictionaryTreeListByType("gender")
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 2 || nodes[0].Label != "男" || nodes[1].Label != "女" {
		t.Fatalf("got %+v", nodes)
	}
}

func TestBuildDetailTree(t *testing.T) {
	detail := func(id, parentID uint) system.SysDictionaryDetail {
		d := system.SysDictionaryDetail{ParentID: &parentID}
		d.ID = id
		return d
	}
	var ids func(nodes []system.SysDictionaryDetail) []any
	ids = func(nodes []system.SysDictionaryDetail) []any {
		out := []any{}
		for _, n := range nodes {
			out = append(out, n.ID, ids(n.Children))
		}
		return out
	}
	// 1 -> 2；3 的父级不存在；4 和 5 循环引用
	got := ids(DictionaryDetailServiceApp.BuildDetailTree([]system.SysDictionaryDetail{
		detail(2, 1), detail(1, 0), detail(3, 99), detail(4, 5), detail(5, 4),
	}))
	want := []any{uint(1), []any{uint(2), []any{}}, uint(3), []any{}, uint(4), []any{uint(5), []any{}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
