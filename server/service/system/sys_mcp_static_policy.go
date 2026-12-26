package system

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	mcpTool "github.com/flipped-aurora/gin-vue-admin/server/mcp"
	sysModel "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"gorm.io/gorm"
)

type McpStaticToolPolicyService struct{}

// LoadPolicy 读取当前持久化在 sys_params 中的静态工具运行时策略，并同步到进程内缓存。
// 当未配置持久化记录或数据库未初始化时，回退返回进程内当前策略（默认空策略）。
func (s *McpStaticToolPolicyService) LoadPolicy(ctx context.Context) (config.MCPStaticToolPolicy, error) {
	if global.GVA_DB == nil || !global.GVA_DB.WithContext(ctx).Migrator().HasTable(&sysModel.SysParams{}) {
		return mcpTool.GetRuntimeStaticToolPolicy(), nil
	}

	var param sysModel.SysParams
	err := global.GVA_DB.WithContext(ctx).
		Where(&sysModel.SysParams{Key: config.MCPStaticToolPolicyParamKey}).
		First(&param).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return mcpTool.GetRuntimeStaticToolPolicy(), nil
		}
		return config.MCPStaticToolPolicy{}, err
	}

	raw := strings.TrimSpace(param.Value)
	if raw == "" {
		return config.MCPStaticToolPolicy{}, nil
	}

	var policy config.MCPStaticToolPolicy
	if err := json.Unmarshal([]byte(raw), &policy); err != nil {
		return config.MCPStaticToolPolicy{}, err
	}
	normalized := policy.Normalize()
	mcpTool.SetRuntimeStaticToolPolicy(normalized)
	return normalized, nil
}

// GetStaticToolsOverview 返回全部已注册静态工具的分类、配置、角色与当前生效状态总览。
func (s *McpStaticToolPolicyService) GetStaticToolsOverview(ctx context.Context) (mcpTool.StaticToolsOverview, error) {
	policy, err := s.LoadPolicy(ctx)
	if err != nil {
		return mcpTool.StaticToolsOverview{}, err
	}
	return mcpTool.BuildStaticToolsOverview(policy), nil
}

// UpdateStaticToolsPolicy 更新并持久化运行时静态工具策略，立即刷新进程内状态与能力目录缓存（无需重启 MCP 服务）。
func (s *McpStaticToolPolicyService) UpdateStaticToolsPolicy(ctx context.Context, policy config.MCPStaticToolPolicy) (mcpTool.StaticToolsOverview, error) {
	normalized := policy.Normalize()
	normalized.UpdatedAt = time.Now().Format(time.RFC3339)

	if global.GVA_DB != nil {
		raw, err := json.Marshal(normalized)
		if err != nil {
			return mcpTool.StaticToolsOverview{}, err
		}

		var existing sysModel.SysParams
		err = global.GVA_DB.WithContext(ctx).
			Where(&sysModel.SysParams{Key: config.MCPStaticToolPolicyParamKey}).
			First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			record := sysModel.SysParams{
				Name:  "MCP 静态工具运行时策略",
				Key:   config.MCPStaticToolPolicyParamKey,
				Value: string(raw),
				Desc:  "由 MCP Tools 管理页面维护的静态工具运行时启用开关与角色策略（生产环境安全锁始终生效）",
			}
			if err := global.GVA_DB.WithContext(ctx).Create(&record).Error; err != nil {
				return mcpTool.StaticToolsOverview{}, err
			}
		} else if err != nil {
			return mcpTool.StaticToolsOverview{}, err
		} else {
			if err := global.GVA_DB.WithContext(ctx).
				Model(&sysModel.SysParams{}).
				Where("id = ?", existing.ID).
				Update("value", string(raw)).Error; err != nil {
				return mcpTool.StaticToolsOverview{}, err
			}
		}
	}

	mcpTool.SetRuntimeStaticToolPolicy(normalized)
	mcpTool.ClearCapabilityCache()
	return mcpTool.BuildStaticToolsOverview(normalized), nil
}
