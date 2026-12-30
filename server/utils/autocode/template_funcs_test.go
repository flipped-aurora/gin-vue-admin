package autocode

import (
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
)

// 时间字段的表单项需要能够选择具体时间，而不仅仅是日期
func TestGenerateFormItemTime(t *testing.T) {
	got := GenerateFormItem(systemReq.AutoCodeField{
		FieldName: "StartTime",
		FieldJson: "startTime",
		FieldDesc: "开始时间",
		FieldType: "time.Time",
		Clearable: true,
	})
	assertDateTimePicker(t, got)
}

func TestPluginFormTemplateTime(t *testing.T) {
	path := filepath.Join("..", "..", "resource", "plugin", "web", "form", "form.vue.tpl")
	tpl, err := template.New(filepath.Base(path)).Funcs(GetTemplateFuncMap()).ParseFiles(path)
	if err != nil {
		t.Fatal(err)
	}
	field := &systemReq.AutoCodeField{FieldName: "StartTime", FieldJson: "startTime", FieldType: "time.Time", Form: true}

	for name, isAdd := range map[string]bool{"新增字段": true, "完整表单": false} {
		t.Run(name, func(t *testing.T) {
			var out strings.Builder
			err := tpl.Execute(&out, systemReq.AutoCode{IsAdd: isAdd, Fields: []*systemReq.AutoCodeField{field}})
			if err != nil {
				t.Fatal(err)
			}
			assertDateTimePicker(t, out.String())
		})
	}
}

func assertDateTimePicker(t *testing.T, got string) {
	t.Helper()
	if n := strings.Count(got, `<el-date-picker v-model="formData.startTime" type="datetime" `); n != 1 {
		t.Errorf("datetime picker count = %d, want 1, output:\n%s", n, got)
	}
}
