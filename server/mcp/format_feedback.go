package mcpTool

import (
	"fmt"
	"sort"
	"strings"

	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
)

type expectedParamSpec struct {
	Name        string         `json:"name"`
	Field       string         `json:"field,omitempty"`
	Type        string         `json:"type"`
	Location    string         `json:"location"`
	Required    bool           `json:"required"`
	Description string         `json:"description,omitempty"`
	Format      string         `json:"format,omitempty"`
	Enum        []any          `json:"enum,omitempty"`
	Default     any            `json:"default,omitempty"`
	Example     any            `json:"example,omitempty"`
	Schema      map[string]any `json:"schema,omitempty"`
}

type commandExpectedFormat struct {
	CommandName   string              `json:"commandName"`
	Method        string              `json:"method"`
	Path          string              `json:"path"`
	ContentType   string              `json:"contentType,omitempty"`
	Parameters    []expectedParamSpec `json:"parameters"`
	ExampleParams map[string]any      `json:"exampleParams"`
	Notes         []string            `json:"notes,omitempty"`
}

func buildCommandExpectedFormat(cmd systemRes.CallerCapabilityCommand) *commandExpectedFormat {
	specs := make([]expectedParamSpec, 0, len(cmd.Parameters))
	for _, p := range cmd.Parameters {
		name := paramDisplayName(p)
		loc := strings.TrimSpace(p.Location)
		if loc == "" {
			if strings.EqualFold(cmd.Method, "GET") || strings.EqualFold(cmd.Method, "HEAD") {
				loc = "query"
			} else {
				loc = "body"
			}
		}
		spec := expectedParamSpec{
			Name:        name,
			Type:        strings.TrimSpace(p.Type),
			Location:    loc,
			Required:    p.Required,
			Description: strings.TrimSpace(p.Description),
			Format:      strings.TrimSpace(p.Format),
			Enum:        p.Enum,
			Default:     p.Default,
			Example:     p.Example,
			Schema:      p.Schema,
		}
		if f := strings.TrimSpace(p.Field); f != "" && f != name {
			spec.Field = f
		}
		if spec.Type == "" {
			spec.Type = "string"
		}
		specs = append(specs, spec)
	}

	example := cmd.ExampleParams
	if len(example) == 0 {
		example = buildCommandExampleParams(cmd.Parameters)
	}

	var notes []string
	if len(cmd.Parameters) == 0 {
		notes = append(notes, "该接口未声明 Swagger 参数定义，传入的 params 将按接口方法直接作为 JSON Body 或 Query 参数透传。")
	} else {
		notes = append(notes, "请将所有参数直接平铺在 execute_gva_api 的 params 对象顶层（不要额外嵌套 body/query/data 层），执行器会按各参数 location 自动装配到 path/query/header/body。")
	}

	return &commandExpectedFormat{
		CommandName:   cmd.CommandName,
		Method:        strings.ToUpper(strings.TrimSpace(cmd.Method)),
		Path:          strings.TrimSpace(cmd.Path),
		ContentType:   strings.TrimSpace(cmd.ContentType),
		Parameters:    specs,
		ExampleParams: example,
		Notes:         notes,
	}
}

func buildCommandExampleParams(params []systemRes.McpManifestParameter) map[string]any {
	example := make(map[string]any)
	if len(params) == 0 {
		return example
	}

	hasRequired := false
	for _, p := range params {
		if p.Required {
			hasRequired = true
			break
		}
	}

	const maxOptionalInExample = 8
	includedOptional := 0
	for _, p := range params {
		key := paramDisplayName(p)
		if key == "" {
			continue
		}
		if !p.Required && isReadOnlyAuditFieldName(key) {
			continue
		}
		lowerKey := strings.ToLower(key)
		isCommonPaging := lowerKey == "page" || lowerKey == "pagesize" || lowerKey == "id"
		if hasRequired && !p.Required && !isCommonPaging {
			continue
		}
		if !hasRequired && includedOptional >= maxOptionalInExample && !isCommonPaging {
			continue
		}
		example[key] = sampleValueForParameter(p)
		if !p.Required {
			includedOptional++
		}
	}
	return example
}

func isReadOnlyAuditFieldName(name string) bool {
	switch normalizeFieldKey(name) {
	case "createdat", "updatedat", "deletedat":
		return true
	default:
		return false
	}
}

func sampleValueForParameter(p systemRes.McpManifestParameter) any {
	if p.Example != nil {
		return p.Example
	}
	if p.Default != nil {
		return p.Default
	}
	if len(p.Enum) > 0 {
		return p.Enum[0]
	}
	if len(p.Schema) > 0 {
		if v := sampleValueFromSchema(p.Schema, 0); v != nil {
			return v
		}
	}
	return sampleScalarByNameAndType(paramDisplayName(p), p.Type, p.Format)
}

func sampleValueFromSchema(schema map[string]any, depth int) any {
	if len(schema) == 0 || depth > 2 {
		return nil
	}
	if ex, ok := schema["example"]; ok && ex != nil {
		return ex
	}
	if enumVal, ok := schema["enum"].([]any); ok && len(enumVal) > 0 {
		return enumVal[0]
	}
	if props, ok := schema["properties"].(map[string]any); ok && len(props) > 0 {
		obj := make(map[string]any)
		requiredSet := extractSchemaRequiredSet(schema["required"])
		requiredNames := make([]string, 0, len(requiredSet))
		optionalNames := make([]string, 0, len(props))
		for k := range props {
			if _, req := requiredSet[k]; req {
				requiredNames = append(requiredNames, k)
				continue
			}
			if isReadOnlyAuditFieldName(k) {
				continue
			}
			optionalNames = append(optionalNames, k)
		}
		sort.Strings(requiredNames)
		sort.Strings(optionalNames)
		names := append(requiredNames, optionalNames...)
		limit := len(names)
		if limit > 8 {
			limit = 8
		}
		for _, k := range names[:limit] {
			sub, _ := props[k].(map[string]any)
			if v := sampleValueFromSchema(sub, depth+1); v != nil {
				obj[k] = v
			} else {
				subType, _ := sub["type"].(string)
				subFormat, _ := sub["format"].(string)
				obj[k] = sampleScalarByNameAndType(k, subType, subFormat)
			}
		}
		return obj
	}
	if t, _ := schema["type"].(string); strings.EqualFold(t, "array") {
		if items, ok := schema["items"].(map[string]any); ok && len(items) > 0 {
			if elem := sampleValueFromSchema(items, depth+1); elem != nil {
				return []any{elem}
			}
			itemType, _ := items["type"].(string)
			itemFormat, _ := items["format"].(string)
			return []any{sampleScalarByNameAndType("item", itemType, itemFormat)}
		}
		return []any{}
	}
	if t, _ := schema["type"].(string); t != "" {
		f, _ := schema["format"].(string)
		return sampleScalarByNameAndType("", t, f)
	}
	return nil
}

func extractSchemaRequiredSet(raw any) map[string]struct{} {
	set := make(map[string]struct{})
	switch v := raw.(type) {
	case []string:
		for _, s := range v {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				set[trimmed] = struct{}{}
			}
		}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				set[strings.TrimSpace(s)] = struct{}{}
			}
		}
	}
	return set
}

func sampleScalarByNameAndType(name, rawType, format string) any {
	lowerName := strings.ToLower(strings.TrimSpace(name))
	jsonType := manifestTypeToJSONType(rawType)
	switch jsonType {
	case "integer":
		switch lowerName {
		case "page":
			return 1
		case "pagesize", "page_size", "limit":
			return 10
		default:
			return 1
		}
	case "number":
		return 0
	case "boolean":
		return true
	case "array":
		itemType := arrayItemJSONType(rawType)
		switch itemType {
		case "integer":
			return []any{1}
		case "number":
			return []any{0}
		case "boolean":
			return []any{true}
		case "object":
			return []any{map[string]any{}}
		default:
			return []any{"example"}
		}
	case "object":
		return map[string]any{}
	default:
		switch strings.ToLower(strings.TrimSpace(format)) {
		case "date-time":
			return "2026-01-01T00:00:00Z"
		case "date":
			return "2026-01-01"
		case "email":
			return "user@example.com"
		}
		switch lowerName {
		case "page":
			return "1"
		case "pagesize", "page_size":
			return "10"
		default:
			return "example"
		}
	}
}

var commonParamWrapperKeys = map[string]struct{}{
	"body":    {},
	"data":    {},
	"payload": {},
	"query":   {},
	"params":  {},
}

func findUnknownParams(params map[string]any, declared []systemRes.McpManifestParameter) ([]string, map[string]string) {
	if len(params) == 0 || len(declared) == 0 {
		return nil, nil
	}

	knownExact := make(map[string]struct{}, len(declared)*2)
	canonicalToName := make(map[string]string, len(declared)*2)
	declaredNames := make([]string, 0, len(declared))

	for _, p := range declared {
		display := paramDisplayName(p)
		if display != "" {
			knownExact[display] = struct{}{}
			canonicalToName[normalizeFieldKey(display)] = display
			declaredNames = append(declaredNames, display)
		}
		if f := strings.TrimSpace(p.Field); f != "" {
			knownExact[f] = struct{}{}
			if _, exists := canonicalToName[normalizeFieldKey(f)]; !exists {
				canonicalToName[normalizeFieldKey(f)] = display
			}
		}
		if fl := strings.TrimSpace(p.Flag); fl != "" {
			if _, exists := canonicalToName[normalizeFieldKey(fl)]; !exists {
				canonicalToName[normalizeFieldKey(fl)] = display
			}
		}
	}

	unknown := make([]string, 0)
	suggestions := make(map[string]string)
	for k := range params {
		if _, ok := knownExact[k]; ok {
			continue
		}
		unknown = append(unknown, k)
	}
	if len(unknown) == 0 {
		return nil, nil
	}
	sort.Strings(unknown)

	for _, k := range unknown {
		lowerK := strings.ToLower(strings.TrimSpace(k))
		if _, isWrapper := commonParamWrapperKeys[lowerK]; isWrapper {
			if nested, ok := params[k].(map[string]any); ok && len(nested) > 0 {
				matchedInner := 0
				for innerKey := range nested {
					if _, exact := knownExact[innerKey]; exact {
						matchedInner++
					} else if _, canon := canonicalToName[normalizeFieldKey(innerKey)]; canon {
						matchedInner++
					}
				}
				if matchedInner > 0 {
					suggestions[k] = fmt.Sprintf("不要额外嵌套 %q 层，请将其内部字段直接平铺在 params 顶层", k)
					continue
				}
			}
		}
		if target, ok := canonicalToName[normalizeFieldKey(k)]; ok && target != "" {
			suggestions[k] = fmt.Sprintf("请改用正确字段名 %q", target)
			continue
		}
		if best := findClosestFieldName(k, declaredNames); best != "" {
			suggestions[k] = fmt.Sprintf("疑似拼写错误，你是否想传 %q？", best)
		}
	}

	if len(suggestions) == 0 {
		suggestions = nil
	}
	return unknown, suggestions
}

func normalizeFieldKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if r == '_' || r == '-' || r == ' ' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func findClosestFieldName(input string, candidates []string) string {
	normIn := normalizeFieldKey(input)
	if len(normIn) < 2 {
		return ""
	}
	bestName := ""
	bestDist := 3
	for _, c := range candidates {
		d := levenshteinDistance(normIn, normalizeFieldKey(c))
		if d < bestDist {
			bestDist = d
			bestName = c
		}
	}
	return bestName
}

func levenshteinDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			curr[j] = m
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}

func isSensitiveFieldName(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	for _, kw := range []string{"password", "passwd", "secret", "token", "apikey", "api_key", "authorization", "cookie", "credential", "privatekey"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func redactParamsForError(params map[string]any, token string) map[string]any {
	if len(params) == 0 {
		return nil
	}
	out := make(map[string]any, len(params))
	for k, v := range params {
		if isSensitiveFieldName(k) {
			out[k] = "[REDACTED]"
			continue
		}
		out[k] = redactValueForError(v, token, 0)
	}
	return out
}

func redactValueForError(val any, token string, depth int) any {
	if depth > 4 {
		return "[TRUNCATED]"
	}
	switch v := val.(type) {
	case string:
		cleaned := sanitizeErrorText(v, token)
		if len(cleaned) > 200 {
			return cleaned[:200] + "..."
		}
		return cleaned
	case map[string]any:
		return redactParamsForError(v, token)
	case []any:
		limit := len(v)
		if limit > 10 {
			limit = 10
		}
		arr := make([]any, 0, limit)
		for i := 0; i < limit; i++ {
			arr = append(arr, redactValueForError(v[i], token, depth+1))
		}
		return arr
	default:
		return v
	}
}

func looksLikeFormatOrValidationError(statusCode int, msg string) bool {
	if statusCode == 400 || statusCode == 415 || statusCode == 422 {
		return true
	}
	lower := strings.ToLower(msg)
	for _, sig := range []string{
		"cannot unmarshal",
		"field validation",
		"validation for",
		"eof",
		"invalid character",
		"parsing time",
		"strconv",
		"missing",
		"required",
		"参数",
		"格式",
		"必填",
		"不能为空",
		"类型",
		"非法",
		"bind",
	} {
		if strings.Contains(lower, sig) {
			return true
		}
	}
	return false
}

func buildCorrectionHint(isPreFlight bool, statusCode int, msg string, unknownParams []string, cmd systemRes.CallerCapabilityCommand) string {
	if len(unknownParams) > 0 {
		return fmt.Sprintf("检测到未定义参数 %v。请参考 suggestions 与 expectedFormat.parameters / exampleParams 修正字段名和结构后，重新调用 execute_gva_api（commandName=%q）。", unknownParams, cmd.CommandName)
	}
	if isPreFlight {
		return fmt.Sprintf("请求参数未通过本地格式校验。请严格对照 expectedFormat.parameters（关注 required、type、schema）与 expectedFormat.exampleParams 修正后，重新调用 execute_gva_api（commandName=%q）。", cmd.CommandName)
	}
	if looksLikeFormatOrValidationError(statusCode, msg) {
		return fmt.Sprintf("服务端返回疑似参数格式或字段校验错误。请对照 expectedFormat.parameters 与 expectedFormat.exampleParams 检查字段名、类型、必填项及嵌套结构，修正后重新调用 execute_gva_api（commandName=%q）。", cmd.CommandName)
	}
	if len(cmd.Parameters) > 0 {
		return "接口执行失败。请先核对 receivedParams 是否符合 expectedFormat.parameters 与 expectedFormat.exampleParams；若格式无误则为业务规则约束，请向用户说明原因而非盲目重试。"
	}
	return "接口执行失败。请结合上游报错信息检查传入参数结构或业务条件。"
}
