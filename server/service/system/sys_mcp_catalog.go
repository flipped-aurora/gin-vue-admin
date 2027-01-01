package system

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	sysModel "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
)

const defaultUngroupedMcpModule = "未分组"

type McpCatalogService struct{}

// McpCallerIdentity 描述当前已认证调用者的身份，Service 层不依赖 gin.Context。
type McpCallerIdentity struct {
	UserID      uint
	Username    string
	AuthorityID uint
}

type effectiveMcpAnnotations struct {
	ReadOnly         bool
	Destructive      bool
	Idempotent       bool
	OpenWorld        bool
	RiskLevel        string
	RequiresApproval bool
}

// 测试替换点：单元测试可注入自定义 Casbin 判定与策略摘要，避免依赖真实 Casbin 表。
var (
	mcpCasbinEnforceFunc      = defaultMcpCasbinEnforce
	mcpCasbinPolicyDigestFunc = defaultMcpCasbinPolicyDigest
)

func defaultMcpCasbinEnforce(authorityID uint, path, method string) (bool, error) {
	enforcer := utils.GetCasbin()
	if enforcer == nil {
		return false, errors.New("casbin enforcer 未初始化")
	}
	return enforcer.Enforce(strconv.Itoa(int(authorityID)), path, method)
}

func defaultMcpCasbinPolicyDigest(authorityID uint) string {
	enforcer := utils.GetCasbin()
	if enforcer == nil {
		return "no-enforcer"
	}
	sub := strconv.Itoa(int(authorityID))
	policies, err := enforcer.GetFilteredPolicy(0, sub)
	if err != nil {
		return "err"
	}
	parts := make([]string, 0, len(policies))
	for _, p := range policies {
		parts = append(parts, strings.Join(p, "|"))
	}
	sort.Strings(parts)
	return shortSha256Hex(strings.Join(parts, "\n"))
}

func shortSha256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:8])
}

func isDevAdminAuthority(authorityID uint) bool {
	if authorityID == 0 {
		return false
	}
	for _, id := range global.GVA_CONFIG.MCP.EffectiveDevAuthorityIDs() {
		if id == authorityID {
			return true
		}
	}
	return false
}

func callerCanStartMcp(authorityID uint) bool {
	if authorityID == 0 {
		return false
	}
	if authorityID == 888 {
		return true
	}
	if ok, err := mcpCasbinEnforceFunc(authorityID, "/autoCode/mcpStart", "POST"); err == nil && ok {
		return true
	}
	if ok, err := mcpCasbinEnforceFunc(authorityID, "/autoCode/mcpRestart", "POST"); err == nil && ok {
		return true
	}
	return false
}

func callerCanRestartMcp(authorityID uint) bool {
	if authorityID == 0 {
		return false
	}
	if authorityID == 888 {
		return true
	}
	if ok, err := mcpCasbinEnforceFunc(authorityID, "/autoCode/mcpRestart", "POST"); err == nil && ok {
		return true
	}
	hasStop, errStop := mcpCasbinEnforceFunc(authorityID, "/autoCode/mcpStop", "POST")
	hasStart, errStart := mcpCasbinEnforceFunc(authorityID, "/autoCode/mcpStart", "POST")
	return errStop == nil && errStart == nil && hasStop && hasStart
}

func deriveConservativeAnnotations(method, path string) effectiveMcpAnnotations {
	m := strings.ToUpper(strings.TrimSpace(method))
	p := strings.ToLower(strings.TrimSpace(path))

	switch m {
	case "GET", "HEAD", "OPTIONS":
		return effectiveMcpAnnotations{
			ReadOnly:         true,
			Destructive:      false,
			Idempotent:       true,
			OpenWorld:        false,
			RiskLevel:        "low",
			RequiresApproval: false,
		}
	case "DELETE":
		return effectiveMcpAnnotations{
			ReadOnly:         false,
			Destructive:      true,
			Idempotent:       true,
			OpenWorld:        false,
			RiskLevel:        "high",
			RequiresApproval: true,
		}
	default:
		// 常见高危写接口按路径关键词升级为高危破坏性操作
		for _, kw := range []string{"delete", "remove", "drop", "reset", "clear", "purge", "restart", "stop", "kill", "setrole", "authority"} {
			if strings.Contains(p, kw) {
				return effectiveMcpAnnotations{
					ReadOnly:         false,
					Destructive:      true,
					Idempotent:       false,
					OpenWorld:        false,
					RiskLevel:        "high",
					RequiresApproval: true,
				}
			}
		}
		return effectiveMcpAnnotations{
			ReadOnly:         false,
			Destructive:      false,
			Idempotent:       m == "PUT",
			OpenWorld:        false,
			RiskLevel:        "medium",
			RequiresApproval: true,
		}
	}
}

func resolveMcpRouterPrefixPath(rawPath string) string {
	prefix := strings.TrimSpace(global.GVA_CONFIG.System.RouterPrefix)
	if prefix == "" || prefix == "/" {
		return rawPath
	}
	prefix = "/" + strings.Trim(prefix, "/")
	clean := rawPath
	if !strings.HasPrefix(clean, "/") {
		clean = "/" + clean
	}
	if strings.HasPrefix(clean, prefix+"/") || clean == prefix {
		return clean
	}
	return prefix + clean
}

// GetCallerCapabilities 按当前登录用户的单角色 Casbin 策略过滤 sys_apis，
// 结合编译期 Swagger 规范自动派生渐进式 MCP 能力目录（开源社区版）。
func (s *McpCatalogService) GetCallerCapabilities(ctx context.Context, caller McpCallerIdentity, includeSchemas bool) (systemRes.CallerCapabilityCatalog, error) {
	if global.GVA_DB == nil {
		return systemRes.CallerCapabilityCatalog{}, errors.New("数据库未初始化")
	}

	var apis []sysModel.SysApi
	if err := global.GVA_DB.WithContext(ctx).
		Order("api_group ASC, id ASC").
		Find(&apis).Error; err != nil {
		return systemRes.CallerCapabilityCatalog{}, err
	}

	spec, _ := loadMcpSwaggerSpec()
	authorityIDs := []uint{}
	if caller.AuthorityID > 0 {
		authorityIDs = []uint{caller.AuthorityID}
	}

	seenEndpoints := make(map[string]struct{}, len(apis))
	usedNames := make(map[string]int, len(apis))
	commands := make([]systemRes.CallerCapabilityCommand, 0, len(apis))
	modulesMap := make(map[string]*systemRes.CallerCapabilityModule)
	digestParts := make([]string, 0, len(apis))

	for _, api := range apis {
		method := strings.ToUpper(strings.TrimSpace(api.Method))
		path := strings.TrimSpace(api.Path)
		if method == "" || path == "" {
			continue
		}
		endpointKey := method + " " + path
		if _, dup := seenEndpoints[endpointKey]; dup {
			continue
		}
		seenEndpoints[endpointKey] = struct{}{}

		if caller.AuthorityID == 0 {
			continue
		}
		casbinPath := path
		allowed, err := mcpCasbinEnforceFunc(caller.AuthorityID, casbinPath, method)
		if err != nil {
			return systemRes.CallerCapabilityCatalog{}, fmt.Errorf("校验接口权限失败: %w", err)
		}
		if !allowed {
			prefixed := resolveMcpRouterPrefixPath(path)
			if prefixed != casbinPath {
				allowed, err = mcpCasbinEnforceFunc(caller.AuthorityID, prefixed, method)
				if err != nil {
					return systemRes.CallerCapabilityCatalog{}, fmt.Errorf("校验接口权限失败: %w", err)
				}
			}
		}
		if !allowed {
			continue
		}

		meta := buildMcpCommandMetaFromAPI(spec, api, usedNames)
		ann := deriveConservativeAnnotations(method, path)

		group := strings.TrimSpace(api.ApiGroup)
		if group == "" {
			group = defaultUngroupedMcpModule
		}

		cmd := systemRes.CallerCapabilityCommand{
			CommandName:      meta.Name,
			ApiID:            api.ID,
			ApiGroup:         group,
			Method:           meta.Method,
			Path:             meta.Path,
			Summary:          meta.Summary,
			Description:      meta.Description,
			ContentType:      meta.ContentType,
			Title:            meta.Summary,
			ReadOnly:         ann.ReadOnly,
			Destructive:      ann.Destructive,
			Idempotent:       ann.Idempotent,
			OpenWorld:        ann.OpenWorld,
			RiskLevel:        ann.RiskLevel,
			RequiresApproval: ann.RequiresApproval,
		}
		if includeSchemas {
			cmd.Parameters = meta.Parameters
			cmd.Response = meta.Response
		}
		commands = append(commands, cmd)
		digestParts = append(digestParts, fmt.Sprintf("%d|%s|%s|%s|%s", api.ID, cmd.CommandName, cmd.Method, cmd.Path, group))

		mod, ok := modulesMap[group]
		if !ok {
			mod = &systemRes.CallerCapabilityModule{
				Name:  group,
				Label: group,
			}
			modulesMap[group] = mod
		}
		mod.ApiCount++
		if cmd.ReadOnly {
			mod.ReadOnlyCount++
		} else {
			mod.WriteCount++
		}
	}

	appendOpenDynamicCapabilities(
		ctx,
		caller,
		authorityIDs,
		includeSchemas,
		usedNames,
		modulesMap,
		&commands,
		&digestParts,
	)

	sort.Slice(commands, func(i, j int) bool {
		if commands[i].ApiGroup != commands[j].ApiGroup {
			return commands[i].ApiGroup < commands[j].ApiGroup
		}
		return commands[i].CommandName < commands[j].CommandName
	})

	modules := make([]systemRes.CallerCapabilityModule, 0, len(modulesMap))
	for _, mod := range modulesMap {
		modules = append(modules, *mod)
	}
	sort.Slice(modules, func(i, j int) bool {
		return modules[i].Name < modules[j].Name
	})

	sort.Strings(digestParts)
	catalogVersion := shortSha256Hex(strings.Join(digestParts, "\n"))
	permissionVersion := mcpCasbinPolicyDigestFunc(caller.AuthorityID)

	var staticPolicyPtr *config.MCPStaticToolPolicy
	if policy, policyErr := (&McpStaticToolPolicyService{}).LoadPolicy(ctx); policyErr == nil {
		normalized := policy.Normalize()
		staticPolicyPtr = &normalized
	}

	return systemRes.CallerCapabilityCatalog{
		CatalogVersion:    catalogVersion,
		PermissionVersion: permissionVersion,
		Edition:           "community",
		ServerVersion:     global.Version,
		Features: &systemRes.CallerCapabilityFeatures{
			ManagedConfig: false,
			SsoTicket:     false,
			MultiRole:     false,
			DataScope:     false,
		},
		User: systemRes.CallerCapabilityUser{
			ID:            caller.UserID,
			Username:      caller.Username,
			MultiRole:     false,
			AuthorityIDs:  authorityIDs,
			IsAdmin:       isDevAdminAuthority(caller.AuthorityID),
			CanStartMcp:   callerCanStartMcp(caller.AuthorityID),
			CanRestartMcp: callerCanRestartMcp(caller.AuthorityID),
		},
		Connection: systemRes.CallerCapabilityConnection{
			McpURL:     global.GVA_CONFIG.MCP.EffectivePublicURL(),
			Transport:  "streamable-http",
			AuthHeader: global.GVA_CONFIG.MCP.EffectiveAuthHeader(),
		},
		StaticToolPolicy: staticPolicyPtr,
		Modules:          modules,
		Commands:         commands,
	}, nil
}
