package system

import (
	"net/url"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/glebarez/sqlite"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

func setupExportTemplateDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "gva.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(&system.SysExportTemplate{}, &system.Condition{}, &system.JoinTemplate{}); err != nil {
		t.Fatal(err)
	}
	if err = db.Exec("CREATE TABLE export_items (id INTEGER PRIMARY KEY, code TEXT)").Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Exec("INSERT INTO export_items (id, code) VALUES (1, 'a'), (2, 'b'), (3, 'c')").Error; err != nil {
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

// exportCodes 按前端 exportExcel 组件的方式传参（encodeURIComponent 后多个值以逗号分隔），返回导出的 code 列
func exportCodes(t *testing.T, operator string, value string) []string {
	t.Helper()
	templateID := "export_items_" + operator
	template := system.SysExportTemplate{
		Name:         "items",
		TableName:    "export_items",
		TemplateID:   templateID,
		TemplateInfo: `{"code":"编码"}`,
		Conditions: []system.Condition{
			{From: "codes", Column: "code", Operator: operator},
		},
	}
	if err := SysExportTemplateServiceApp.CreateSysExportTemplate(&template); err != nil {
		t.Fatal(err)
	}
	params := url.Values{"params": {"codes=" + url.QueryEscape(value)}}
	file, _, err := SysExportTemplateServiceApp.ExportExcel(templateID, params)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := f.GetRows("Sheet1")
	if err != nil {
		t.Fatal(err)
	}
	codes := []string{}
	for _, row := range rows[1:] { // 第一行是表头
		codes = append(codes, row[0])
	}
	sort.Strings(codes)
	return codes
}

func TestExportExcelInConditionWithMultipleValues(t *testing.T) {
	setupExportTemplateDB(t)

	if got, want := exportCodes(t, "IN", "a,b"), []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("IN a,b: got %v, want %v", got, want)
	}
	if got, want := exportCodes(t, "NOT IN", "a, b"), []string{"c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("NOT IN a, b: got %v, want %v", got, want)
	}
}
