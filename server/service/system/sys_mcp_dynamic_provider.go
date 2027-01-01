package system

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	pluginv2 "github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2"
	"go.uber.org/zap"
)

var (
	dynamicMcpCommandNameRegexp = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

	reservedMcpToolNames = map[string]struct{}{
		"list_business_modules":       {},
		"get_module_apis":             {},
		"execute_gva_api":             {},
		"create_api":                  {},
		"list_all_apis":               {},
		"generate_dictionary_options": {},
		"query_dictionaries":          {},
		"gva_analyze":                 {},
		"gva_execute":                 {},
		"gva_review":                  {},
		"create_menu":                 {},
		"list_all_menus":              {},
		"assign_user_org":             {},
		"query_org_members":           {},
		"query_org_structure":         {},
		"requirement_analyzer":        {},
		"assign_api_to_role":          {},
		"batch_assign_apis_to_role":   {},
		"set_role_data_scope":         {},
		"assign_menu_to_role":         {},
	}
)

func invokeOpenDynamicProviderSafe(
	ctx context.Context,
	entry pluginv2.NamedDynamicCapabilityProvider,
	caller pluginv2.DynamicCapabilityCaller,
) (res pluginv2.DynamicCapabilityResult, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("provider %s panic: %v", entry.Name, r)
		}
	}()
	return entry.Provider(ctx, caller)
}

func isValidDynamicHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func isValidDynamicAPIPath(path string) bool {
	if path == "" || !strings.HasPrefix(path, "/") {
		return false
	}
	if strings.Contains(path, "..") || strings.ContainsAny(path, " \t\r\n") {
		return false
	}
	lower := strings.ToLower(path)
	if strings.HasPrefix(lower, "//") || strings.Contains(lower, "://") {
		return false
	}
	return true
}

func allocateUniqueDynamicCommandName(base string, usedNames map[string]int) string {
	key := strings.ToLower(base)
	if _, exists := usedNames[key]; !exists {
		usedNames[key] = 1
		return base
	}
	for n := usedNames[key] + 1; ; n++ {
		candidate := fmt.Sprintf("%s-%d", base, n)
		candKey := strings.ToLower(candidate)
		if _, exists := usedNames[candKey]; !exists {
			usedNames[key] = n
			usedNames[candKey] = 1
			return candidate
		}
	}
}

func convertDynamicParamsToOpen(params []pluginv2.DynamicCapabilityParameter) []systemRes.McpManifestParameter {
	if len(params) == 0 {
		return nil
	}
	out := make([]systemRes.McpManifestParameter, len(params))
	for i, p := range params {
		out[i] = systemRes.McpManifestParameter{
			Name:        p.Name,
			Flag:        p.Flag,
			Type:        p.Type,
			Required:    p.Required,
			Description: p.Description,
			Location:    p.Location,
			Field:       p.Field,
			Format:      p.Format,
			Enum:        p.Enum,
			Default:     p.Default,
			Example:     p.Example,
			Schema:      p.Schema,
		}
	}
	return out
}

func convertDynamicResponseToOpen(fields []pluginv2.DynamicCapabilityResponseField) []systemRes.McpManifestResponseField {
	if len(fields) == 0 {
		return nil
	}
	out := make([]systemRes.McpManifestResponseField, len(fields))
	for i, f := range fields {
		out[i] = systemRes.McpManifestResponseField{
			Name:        f.Name,
			Description: f.Description,
		}
	}
	return out
}

func normalizeOpenDynamicCommand(
	raw pluginv2.DynamicCapabilityCommand,
	usedNames map[string]int,
) (systemRes.CallerCapabilityCommand, bool, string) {
	method := strings.ToUpper(strings.TrimSpace(raw.Method))
	if !isValidDynamicHTTPMethod(method) {
		return systemRes.CallerCapabilityCommand{}, false, fmt.Sprintf("非法 HTTP 方法 %q", raw.Method)
	}
	path := strings.TrimSpace(raw.Path)
	if !isValidDynamicAPIPath(path) {
		return systemRes.CallerCapabilityCommand{}, false, fmt.Sprintf("非法 API 路径 %q", raw.Path)
	}
	rawName := strings.TrimSpace(raw.CommandName)
	if rawName == "" || !dynamicMcpCommandNameRegexp.MatchString(rawName) {
		return systemRes.CallerCapabilityCommand{}, false, fmt.Sprintf("非法命令名 %q", raw.CommandName)
	}
	if _, reserved := reservedMcpToolNames[strings.ToLower(rawName)]; reserved {
		return systemRes.CallerCapabilityCommand{}, false, fmt.Sprintf("命令名 %q 与系统保留工具名冲突", rawName)
	}

	cmdName := allocateUniqueDynamicCommandName(rawName, usedNames)
	group := strings.TrimSpace(raw.ApiGroup)
	if group == "" {
		group = defaultUngroupedMcpModule
	}

	defaults := deriveConservativeAnnotations(method, path)
	riskLevel := strings.ToLower(strings.TrimSpace(raw.RiskLevel))
	readOnly := raw.ReadOnly
	destructive := raw.Destructive
	idempotent := raw.Idempotent
	requiresApproval := raw.RequiresApproval
	switch riskLevel {
	case "low", "medium", "high":
	default:
		riskLevel = defaults.RiskLevel
		readOnly = defaults.ReadOnly
		destructive = defaults.Destructive
		idempotent = defaults.Idempotent
		requiresApproval = defaults.RequiresApproval
	}

	summary := strings.TrimSpace(raw.Summary)
	if summary == "" {
		summary = strings.TrimSpace(raw.Title)
	}
	if summary == "" {
		summary = fmt.Sprintf("%s %s", method, path)
	}
	title := strings.TrimSpace(raw.Title)
	if title == "" {
		title = summary
	}

	return systemRes.CallerCapabilityCommand{
		CommandName:      cmdName,
		ApiID:            raw.ApiID,
		ApiGroup:         group,
		Method:           method,
		Path:             path,
		Summary:          summary,
		Description:      strings.TrimSpace(raw.Description),
		ContentType:      strings.TrimSpace(raw.ContentType),
		Title:            title,
		ReadOnly:         readOnly,
		Destructive:      destructive,
		Idempotent:       idempotent,
		OpenWorld:        raw.OpenWorld,
		RiskLevel:        riskLevel,
		RequiresApproval: requiresApproval,
		Parameters:       convertDynamicParamsToOpen(raw.Parameters),
		Response:         convertDynamicResponseToOpen(raw.Response),
		ExampleParams:    raw.ExampleParams,
	}, true, ""
}

func appendOpenDynamicCapabilities(
	ctx context.Context,
	caller McpCallerIdentity,
	authorityIDs []uint,
	includeSchemas bool,
	usedNames map[string]int,
	modulesMap map[string]*systemRes.CallerCapabilityModule,
	commands *[]systemRes.CallerCapabilityCommand,
	digestParts *[]string,
) {
	if caller.AuthorityID == 0 {
		return
	}
	providers := pluginv2.SnapshotDynamicCapabilityProviders()
	if len(providers) == 0 {
		return
	}

	*digestParts = append(*digestParts, "dyn:gen:"+strconv.FormatUint(pluginv2.DynamicCapabilityGeneration(), 10))
	providerCaller := pluginv2.DynamicCapabilityCaller{
		UserID:       caller.UserID,
		Username:     caller.Username,
		MultiRole:    false,
		AuthorityIDs: authorityIDs,
	}

	for _, entry := range providers {
		res, err := invokeOpenDynamicProviderSafe(ctx, entry, providerCaller)
		if err != nil {
			if global.GVA_LOG != nil {
				global.GVA_LOG.Warn("动态能力提供者执行失败，已跳过", zap.String("provider", entry.Name), zap.Error(err))
			}
			continue
		}
		if d := strings.TrimSpace(res.Digest); d != "" {
			*digestParts = append(*digestParts, "dyn:digest:"+entry.Name+":"+d)
		}

		labelByGroup := make(map[string]string, len(res.Modules))
		for _, m := range res.Modules {
			g := strings.TrimSpace(m.Name)
			lbl := strings.TrimSpace(m.Label)
			if g != "" && lbl != "" {
				labelByGroup[g] = lbl
			}
		}

		for _, rawCmd := range res.Commands {
			cmd, ok, reason := normalizeOpenDynamicCommand(rawCmd, usedNames)
			if !ok {
				if global.GVA_LOG != nil {
					global.GVA_LOG.Warn("跳过非法的动态能力命令", zap.String("provider", entry.Name), zap.String("reason", reason))
				}
				continue
			}

			allowed, err := mcpCasbinEnforceFunc(caller.AuthorityID, cmd.Path, cmd.Method)
			if err != nil {
				if global.GVA_LOG != nil {
					global.GVA_LOG.Warn("校验动态能力命令 Casbin 权限失败，已跳过", zap.String("provider", entry.Name), zap.String("path", cmd.Path), zap.Error(err))
				}
				continue
			}
			if !allowed {
				prefixed := resolveMcpRouterPrefixPath(cmd.Path)
				if prefixed != cmd.Path {
					allowed, err = mcpCasbinEnforceFunc(caller.AuthorityID, prefixed, cmd.Method)
					if err != nil {
						continue
					}
				}
			}
			if !allowed {
				continue
			}

			*digestParts = append(*digestParts, fmt.Sprintf(
				"dyn:cmd:%s:%s:%s:%s:%s:%t:%t:%d",
				entry.Name,
				cmd.CommandName,
				cmd.Method,
				cmd.Path,
				cmd.ApiGroup,
				cmd.ReadOnly,
				cmd.RequiresApproval,
				len(cmd.Parameters),
			))

			if !includeSchemas {
				cmd.Parameters = nil
				cmd.Response = nil
			}

			mod, exists := modulesMap[cmd.ApiGroup]
			if !exists {
				label := labelByGroup[cmd.ApiGroup]
				if label == "" {
					label = cmd.ApiGroup
				}
				mod = &systemRes.CallerCapabilityModule{
					Name:  cmd.ApiGroup,
					Label: label,
				}
				modulesMap[cmd.ApiGroup] = mod
			} else if lbl := labelByGroup[cmd.ApiGroup]; lbl != "" && mod.Label == mod.Name {
				mod.Label = lbl
			}
			mod.ApiCount++
			if cmd.ReadOnly {
				mod.ReadOnlyCount++
			} else {
				mod.WriteCount++
			}

			*commands = append(*commands, cmd)
		}
	}
}
