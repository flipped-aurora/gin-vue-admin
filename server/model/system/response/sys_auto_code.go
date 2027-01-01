package response

import "github.com/flipped-aurora/gin-vue-admin/server/model/system"

type Db struct {
	Database string `json:"database" gorm:"column:database"` // 数据库名称
}

type Table struct {
	TableName string `json:"tableName" gorm:"column:table_name"` // 数据表名称
}

type Column struct {
	DataType      string `json:"dataType" gorm:"column:data_type"`           // 数据库字段类型（如 varchar/bigint）
	ColumnName    string `json:"columnName" gorm:"column:column_name"`       // 数据库列名
	DataTypeLong  string `json:"dataTypeLong" gorm:"column:data_type_long"`  // 字段长度或精度定义
	ColumnComment string `json:"columnComment" gorm:"column:column_comment"` // 数据库列注释
	PrimaryKey    bool   `json:"primaryKey" gorm:"column:primary_key"`       // 是否为主键列
}

type PluginInfo struct {
	PluginName   string                 `json:"pluginName"`   // 插件名称
	PluginType   string                 `json:"pluginType"`   // 插件形态：web（仅前端）/ server（仅后端）/ full（全栈）
	Apis         []system.SysApi        `json:"apis"`         // 插件内声明的 API 列表
	Menus        []system.SysBaseMenu   `json:"menus"`        // 插件内声明的菜单列表
	Dictionaries []system.SysDictionary `json:"dictionaries"` // 插件内声明的数据字典列表
}
