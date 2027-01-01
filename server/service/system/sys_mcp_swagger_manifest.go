package system

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/docs"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	sysModel "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
)

type mcpSwaggerSpec struct {
	BasePath       string                               `json:"basePath"`
	Paths          map[string]mcpSwaggerPathItem        `json:"paths"`
	Definitions    map[string]mcpSwaggerDefinition      `json:"definitions"`
	RawDefinitions map[string]map[string]interface{}    `json:"-"`
}

type mcpSwaggerPathItem map[string]mcpSwaggerOperation

type mcpSwaggerOperation struct {
	Summary     string                        `json:"summary"`
	Description string                        `json:"description"`
	Consumes    []string                      `json:"consumes"`
	Produces    []string                      `json:"produces"`
	Parameters  []mcpSwaggerParameter         `json:"parameters"`
	Responses   map[string]mcpSwaggerResponse `json:"responses"`
}

type mcpSwaggerParameter struct {
	Name        string                 `json:"name"`
	In          string                 `json:"in"`
	Description string                 `json:"description"`
	Required    bool                   `json:"required"`
	Type        string                 `json:"type"`
	Format      string                 `json:"format"`
	Enum        []any                  `json:"enum"`
	Default     any                    `json:"default"`
	Example     any                    `json:"example"`
	Items       map[string]interface{} `json:"items"`
	Schema      map[string]interface{} `json:"schema"`
}

type mcpSwaggerResponse struct {
	Description string                 `json:"description"`
	Schema      map[string]interface{} `json:"schema"`
}

type mcpSwaggerDefinition struct {
	Required   []string                      `json:"required"`
	Properties map[string]mcpSwaggerProperty `json:"properties"`
}

type mcpSwaggerProperty struct {
	Type        string                 `json:"type"`
	Format      string                 `json:"format"`
	Description string                 `json:"description"`
	Ref         string                 `json:"$ref"`
	Enum        []any                  `json:"enum"`
	Default     any                    `json:"default"`
	Example     any                    `json:"example"`
	Items       map[string]interface{} `json:"items"`
	Properties  map[string]interface{} `json:"properties"`
	Required    []string               `json:"required"`
}

type derivedMcpCommandMeta struct {
	Name        string
	Summary     string
	Description string
	Method      string
	Path        string
	ContentType string
	Parameters  []systemRes.McpManifestParameter
	Response    []systemRes.McpManifestResponseField
}

var (
	mcpNonAlnumRegexp    = regexp.MustCompile(`[^a-z0-9]+`)
	mcpCamelBoundaryExpr = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

const (
	mcpMaxParamSchemaDepth = 3
	mcpResponseMaxDepth    = 3
)

func loadMcpSwaggerSpec() (*mcpSwaggerSpec, error) {
	doc := docs.SwaggerInfo.ReadDoc()
	return parseMcpSwaggerSpecJSON(doc)
}

func parseMcpSwaggerSpecJSON(doc string) (*mcpSwaggerSpec, error) {
	var spec mcpSwaggerSpec
	if err := json.Unmarshal([]byte(doc), &spec); err != nil {
		return nil, err
	}
	var rawDefs struct {
		Definitions map[string]map[string]interface{} `json:"definitions"`
	}
	if err := json.Unmarshal([]byte(doc), &rawDefs); err != nil {
		return nil, err
	}
	spec.RawDefinitions = rawDefs.Definitions
	if spec.BasePath == "" {
		spec.BasePath = strings.TrimSpace(global.GVA_CONFIG.System.RouterPrefix)
		if spec.BasePath != "" && !strings.HasPrefix(spec.BasePath, "/") {
			spec.BasePath = "/" + spec.BasePath
		}
	}
	return &spec, nil
}

func buildMcpCommandMetaFromAPI(spec *mcpSwaggerSpec, api sysModel.SysApi, usedNames map[string]int) derivedMcpCommandMeta {
	operation, resolvedPath := resolveMcpSwaggerOperation(spec, api.Path, api.Method)
	name := uniqueMcpCommandName(deriveSingleSegmentSlugFromAPI(api), usedNames)

	summary := strings.TrimSpace(api.Description)
	if strings.TrimSpace(operation.Summary) != "" {
		summary = strings.TrimSpace(operation.Summary)
	}
	description := strings.TrimSpace(operation.Description)
	if description == "" {
		description = summary
	}

	contentType := "application/json"
	if len(operation.Consumes) > 0 && strings.TrimSpace(operation.Consumes[0]) != "" {
		contentType = strings.TrimSpace(operation.Consumes[0])
	}

	params := mcpSwaggerParamsToManifest(operation.Parameters, spec)
	responseFields := mcpSwaggerResponseToFields(operation, spec)
	fullPath := normalizeMcpManifestPath(specBasePath(spec), resolvedPath)

	return derivedMcpCommandMeta{
		Name:        name,
		Summary:     summary,
		Description: description,
		Method:      strings.ToUpper(strings.TrimSpace(api.Method)),
		Path:        fullPath,
		ContentType: contentType,
		Parameters:  params,
		Response:    responseFields,
	}
}

func specBasePath(spec *mcpSwaggerSpec) string {
	if spec == nil {
		return ""
	}
	return spec.BasePath
}

func resolveMcpSwaggerOperation(spec *mcpSwaggerSpec, path string, method string) (mcpSwaggerOperation, string) {
	if spec == nil {
		return mcpSwaggerOperation{}, path
	}
	methodLower := strings.ToLower(strings.TrimSpace(method))
	if item, ok := spec.Paths[path]; ok {
		if op, exists := item[methodLower]; exists {
			return op, path
		}
	}
	targetNorm := normalizeMcpSwaggerMatchPath(path, spec.BasePath)
	if targetNorm != "" {
		keys := make([]string, 0, len(spec.Paths))
		for k := range spec.Paths {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if normalizeMcpSwaggerMatchPath(k, spec.BasePath) != targetNorm {
				continue
			}
			if op, exists := spec.Paths[k][methodLower]; exists {
				return op, k
			}
		}
	}
	return mcpSwaggerOperation{}, path
}

func normalizeMcpSwaggerMatchPath(rawPath, basePath string) string {
	p := strings.TrimSpace(rawPath)
	if p == "" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	base := strings.TrimSpace(basePath)
	if base != "" && base != "/" {
		base = "/" + strings.Trim(base, "/")
		if strings.HasPrefix(p, base+"/") {
			p = strings.TrimPrefix(p, base)
		}
	}
	p = strings.TrimRight(p, "/")
	if p == "" {
		return "/"
	}
	segments := strings.Split(p, "/")
	for i, seg := range segments {
		if strings.HasPrefix(seg, ":") && len(seg) > 1 {
			segments[i] = "{param}"
		} else if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") && len(seg) > 2 {
			segments[i] = "{param}"
		}
	}
	return strings.Join(segments, "/")
}

func uniqueMcpCommandName(name string, used map[string]int) string {
	base := sanitizeMcpSlug(name)
	if base == "" {
		base = "command"
	}
	count := used[base]
	used[base] = count + 1
	if count == 0 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, count+1)
}

func deriveSingleSegmentSlugFromAPI(api sysModel.SysApi) string {
	segments := strings.Split(strings.Trim(strings.TrimSpace(api.Path), "/"), "/")
	if len(segments) >= 2 {
		resource := sanitizeMcpSlug(segments[0])
		actionRaw := trimMcpAPIVerbPrefix(segments[len(segments)-1])
		action := sanitizeMcpSlug(actionRaw)
		if resource != "" && action != "" {
			if action == resource {
				return resource
			}
			if strings.HasPrefix(action, resource+"-") {
				action = strings.TrimPrefix(action, resource+"-")
			}
			if action != "" {
				return resource + "-" + action
			}
		}
	}
	for i := len(segments) - 1; i >= 0; i-- {
		segment := trimMcpAPIVerbPrefix(segments[i])
		if slug := sanitizeMcpSlug(segment); slug != "" {
			return slug
		}
	}
	fallback := sanitizeMcpSlug(strings.ToLower(strings.TrimSpace(api.Method)))
	if fallback == "" {
		fallback = "command"
	}
	if api.ID > 0 {
		return fmt.Sprintf("%s-%d", fallback, api.ID)
	}
	return fallback
}

func trimMcpAPIVerbPrefix(value string) string {
	prefixes := []string{"get", "create", "update", "delete", "set", "find", "list"}
	trimmed := strings.TrimSpace(value)
	lower := strings.ToLower(trimmed)
	for _, prefix := range prefixes {
		if strings.HasPrefix(lower, prefix) && len(trimmed) > len(prefix) {
			return trimmed[len(prefix):]
		}
	}
	return trimmed
}

func sanitizeMcpSlug(input string) string {
	value := strings.TrimSpace(input)
	if value == "" {
		return ""
	}
	value = strings.TrimPrefix(value, ":")
	value = strings.Trim(value, "{}")
	value = mcpCamelBoundaryExpr.ReplaceAllString(value, `${1}-${2}`)
	value = strings.ToLower(value)
	value = strings.ReplaceAll(value, "_", "-")
	value = mcpNonAlnumRegexp.ReplaceAllString(value, "-")
	value = strings.Trim(value, "-")
	return value
}

func normalizeMcpManifestPath(basePath string, path string) string {
	base := strings.TrimSpace(basePath)
	body := strings.TrimSpace(path)
	if base == "" || base == "/" {
		if body == "" {
			return "/"
		}
		if strings.HasPrefix(body, "/") {
			return body
		}
		return "/" + body
	}
	base = "/" + strings.Trim(base, "/")
	if body == "" || body == "/" {
		return base
	}
	body = "/" + strings.Trim(body, "/")
	if strings.HasPrefix(body, base+"/") || body == base {
		return body
	}
	return base + body
}

func mcpSwaggerParamsToManifest(params []mcpSwaggerParameter, spec *mcpSwaggerSpec) []systemRes.McpManifestParameter {
	result := make([]systemRes.McpManifestParameter, 0, len(params))
	for _, param := range params {
		if strings.EqualFold(param.Name, "x-token") {
			continue
		}
		if expanded := expandMcpBodySchemaParameters(param, spec); len(expanded) > 0 {
			result = append(result, expanded...)
			continue
		}
		typeName := detectMcpSwaggerType(param)
		var paramSchema map[string]any
		if len(param.Schema) > 0 {
			paramSchema = resolveCompactMcpSwaggerSchema(param.Schema, spec, 0, map[string]bool{})
		} else if len(param.Items) > 0 && strings.EqualFold(strings.TrimSpace(param.Type), "array") {
			paramSchema = map[string]any{
				"type":  "array",
				"items": resolveCompactMcpSwaggerSchema(param.Items, spec, 1, map[string]bool{}),
			}
		}
		result = append(result, systemRes.McpManifestParameter{
			Name:        param.Name,
			Flag:        sanitizeMcpSlug(param.Name),
			Type:        typeName,
			Required:    param.Required,
			Description: strings.TrimSpace(param.Description),
			Location:    param.In,
			Field:       param.Name,
			Format:      strings.TrimSpace(param.Format),
			Enum:        param.Enum,
			Default:     param.Default,
			Example:     param.Example,
			Schema:      paramSchema,
		})
	}
	return result
}

func detectMcpSwaggerType(param mcpSwaggerParameter) string {
	if t := strings.TrimSpace(param.Type); t != "" {
		if strings.EqualFold(t, "array") && len(param.Items) > 0 {
			if itemType, ok := param.Items["type"].(string); ok && strings.TrimSpace(itemType) != "" && !strings.EqualFold(itemType, "object") && !strings.EqualFold(itemType, "array") {
				return "[]" + strings.TrimSpace(itemType)
			}
		}
		return t
	}
	if _, ok := param.Schema["$ref"]; ok {
		return "json"
	}
	if len(param.Schema) > 0 {
		if t, ok := param.Schema["type"].(string); ok && strings.TrimSpace(t) != "" {
			return strings.TrimSpace(t)
		}
		return "json"
	}
	return "string"
}

func expandMcpBodySchemaParameters(param mcpSwaggerParameter, spec *mcpSwaggerSpec) []systemRes.McpManifestParameter {
	if spec == nil || len(param.Schema) == 0 {
		return nil
	}
	defName := resolveMcpSchemaRef(param.Schema)
	if defName == "" {
		return nil
	}
	def, ok := spec.Definitions[defName]
	if !ok || len(def.Properties) == 0 {
		return nil
	}
	requiredSet := make(map[string]struct{}, len(def.Required))
	for _, r := range def.Required {
		if trimmed := strings.TrimSpace(r); trimmed != "" {
			requiredSet[trimmed] = struct{}{}
		}
	}
	propNames := make([]string, 0, len(def.Properties))
	for name := range def.Properties {
		propNames = append(propNames, name)
	}
	sort.Strings(propNames)
	result := make([]systemRes.McpManifestParameter, 0, len(propNames))
	for _, name := range propNames {
		prop := def.Properties[name]
		_, isRequired := requiredSet[name]
		propSchema := buildCompactMcpPropertySchema(prop, spec, map[string]bool{defName: true})
		result = append(result, systemRes.McpManifestParameter{
			Name:        name,
			Flag:        sanitizeMcpSlug(name),
			Type:        detectMcpPropertyType(prop),
			Required:    isRequired,
			Description: strings.TrimSpace(prop.Description),
			Location:    param.In,
			Field:       name,
			Format:      strings.TrimSpace(prop.Format),
			Enum:        prop.Enum,
			Default:     prop.Default,
			Example:     prop.Example,
			Schema:      propSchema,
		})
	}
	return result
}

func buildCompactMcpPropertySchema(prop mcpSwaggerProperty, spec *mcpSwaggerSpec, visited map[string]bool) map[string]any {
	if strings.TrimSpace(prop.Ref) != "" {
		return resolveCompactMcpSwaggerSchema(map[string]interface{}{"$ref": prop.Ref}, spec, 1, visited)
	}
	if strings.EqualFold(strings.TrimSpace(prop.Type), "array") && len(prop.Items) > 0 {
		itemsSchema := resolveCompactMcpSwaggerSchema(prop.Items, spec, 1, visited)
		if len(itemsSchema) > 0 {
			return map[string]any{
				"type":  "array",
				"items": itemsSchema,
			}
		}
	}
	if len(prop.Properties) > 0 {
		raw := map[string]interface{}{
			"type":       "object",
			"properties": prop.Properties,
		}
		if len(prop.Required) > 0 {
			reqAny := make([]interface{}, 0, len(prop.Required))
			for _, r := range prop.Required {
				reqAny = append(reqAny, r)
			}
			raw["required"] = reqAny
		}
		return resolveCompactMcpSwaggerSchema(raw, spec, 1, visited)
	}
	return nil
}

func resolveCompactMcpSwaggerSchema(schema map[string]interface{}, spec *mcpSwaggerSpec, depth int, visited map[string]bool) map[string]any {
	if len(schema) == 0 || depth > mcpMaxParamSchemaDepth {
		return nil
	}
	if refName := resolveMcpSchemaRef(schema); refName != "" {
		if visited[refName] {
			return map[string]any{"type": "object", "description": "递归引用 " + refName}
		}
		nextVisited := make(map[string]bool, len(visited)+1)
		for k, v := range visited {
			nextVisited[k] = v
		}
		nextVisited[refName] = true
		if spec != nil {
			if rawDef, ok := spec.RawDefinitions[refName]; ok && len(rawDef) > 0 {
				return resolveCompactMcpSwaggerSchema(rawDef, spec, depth, nextVisited)
			}
			if typedDef, ok := spec.Definitions[refName]; ok && len(typedDef.Properties) > 0 {
				return compactMcpFromTypedDefinition(typedDef, spec, depth, nextVisited)
			}
		}
		return map[string]any{"type": "object"}
	}

	out := map[string]any{}
	if t, ok := schema["type"].(string); ok && strings.TrimSpace(t) != "" {
		out["type"] = strings.TrimSpace(t)
	}
	if f, ok := schema["format"].(string); ok && strings.TrimSpace(f) != "" {
		out["format"] = strings.TrimSpace(f)
	}
	if d, ok := schema["description"].(string); ok && strings.TrimSpace(d) != "" {
		out["description"] = strings.TrimSpace(d)
	}
	if enumVal, ok := schema["enum"].([]interface{}); ok && len(enumVal) > 0 {
		out["enum"] = enumVal
	}
	if ex, ok := schema["example"]; ok && ex != nil {
		out["example"] = ex
	}
	if reqRaw, ok := schema["required"].([]interface{}); ok && len(reqRaw) > 0 {
		reqList := make([]string, 0, len(reqRaw))
		for _, item := range reqRaw {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				reqList = append(reqList, strings.TrimSpace(s))
			}
		}
		if len(reqList) > 0 {
			sort.Strings(reqList)
			out["required"] = reqList
		}
	}
	if props, ok := schema["properties"].(map[string]interface{}); ok && len(props) > 0 {
		if _, hasType := out["type"]; !hasType {
			out["type"] = "object"
		}
		if depth < mcpMaxParamSchemaDepth {
			compactProps := make(map[string]any, len(props))
			names := make([]string, 0, len(props))
			for k := range props {
				names = append(names, k)
			}
			sort.Strings(names)
			for _, k := range names {
				if sub, ok := props[k].(map[string]interface{}); ok {
					if resolved := resolveCompactMcpSwaggerSchema(sub, spec, depth+1, visited); len(resolved) > 0 {
						compactProps[k] = resolved
					}
				}
			}
			if len(compactProps) > 0 {
				out["properties"] = compactProps
			}
		}
	}
	if items, ok := schema["items"].(map[string]interface{}); ok && len(items) > 0 {
		out["type"] = "array"
		if resolved := resolveCompactMcpSwaggerSchema(items, spec, depth+1, visited); len(resolved) > 0 {
			out["items"] = resolved
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func compactMcpFromTypedDefinition(def mcpSwaggerDefinition, spec *mcpSwaggerSpec, depth int, visited map[string]bool) map[string]any {
	out := map[string]any{"type": "object"}
	if len(def.Required) > 0 {
		req := append([]string(nil), def.Required...)
		sort.Strings(req)
		out["required"] = req
	}
	if depth >= mcpMaxParamSchemaDepth || len(def.Properties) == 0 {
		return out
	}
	props := make(map[string]any, len(def.Properties))
	names := make([]string, 0, len(def.Properties))
	for k := range def.Properties {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		p := def.Properties[k]
		if sub := buildCompactMcpPropertySchema(p, spec, visited); len(sub) > 0 {
			if p.Description != "" {
				sub["description"] = strings.TrimSpace(p.Description)
			}
			props[k] = sub
			continue
		}
		entry := map[string]any{"type": detectMcpPropertyType(p)}
		if strings.TrimSpace(p.Format) != "" {
			entry["format"] = strings.TrimSpace(p.Format)
		}
		if strings.TrimSpace(p.Description) != "" {
			entry["description"] = strings.TrimSpace(p.Description)
		}
		if len(p.Enum) > 0 {
			entry["enum"] = p.Enum
		}
		props[k] = entry
	}
	out["properties"] = props
	return out
}

func mcpSwaggerResponseToFields(operation mcpSwaggerOperation, spec *mcpSwaggerSpec) []systemRes.McpManifestResponseField {
	if spec == nil {
		return nil
	}
	resp := pickMcp2xxResponse(operation.Responses)
	if resp == nil || len(resp.Schema) == 0 {
		return nil
	}
	dataSchema := extractMcpResponseData(resp.Schema)
	if dataSchema == nil {
		return nil
	}
	return expandMcpResponseNode(dataSchema, spec, "", 1)
}

func pickMcp2xxResponse(responses map[string]mcpSwaggerResponse) *mcpSwaggerResponse {
	codes := make([]string, 0, len(responses))
	for code := range responses {
		if len(code) == 3 && code[0] == '2' {
			codes = append(codes, code)
		}
	}
	sort.Strings(codes)
	if len(codes) == 0 {
		return nil
	}
	r := responses[codes[0]]
	return &r
}

func extractMcpResponseData(schema map[string]interface{}) map[string]interface{} {
	candidates := []map[string]interface{}{schema}
	if allOf, ok := schema["allOf"].([]interface{}); ok {
		for _, raw := range allOf {
			if obj, ok := raw.(map[string]interface{}); ok {
				candidates = append(candidates, obj)
			}
		}
	}
	for _, c := range candidates {
		props, ok := c["properties"].(map[string]interface{})
		if !ok {
			continue
		}
		if data, ok := props["data"].(map[string]interface{}); ok {
			return data
		}
	}
	return nil
}

func expandMcpResponseNode(schema map[string]interface{}, spec *mcpSwaggerSpec, prefix string, depth int) []systemRes.McpManifestResponseField {
	props := resolveMcpResponseProps(schema, spec)
	if len(props) == 0 || depth > mcpResponseMaxDepth {
		return nil
	}
	names := make([]string, 0, len(props))
	for name := range props {
		names = append(names, name)
	}
	sort.Strings(names)
	fields := make([]systemRes.McpManifestResponseField, 0, len(names))
	for _, name := range names {
		propMap, _ := props[name].(map[string]interface{})
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		if depth < mcpResponseMaxDepth {
			if child := expandMcpResponseNode(propMap, spec, path, depth+1); len(child) > 0 {
				fields = append(fields, child...)
				continue
			}
		}
		desc, _ := propMap["description"].(string)
		fields = append(fields, systemRes.McpManifestResponseField{
			Name:        path,
			Description: strings.TrimSpace(desc),
		})
	}
	return fields
}

func resolveMcpResponseProps(schema map[string]interface{}, spec *mcpSwaggerSpec) map[string]interface{} {
	if len(schema) == 0 {
		return nil
	}
	if name := resolveMcpSchemaRef(schema); name != "" {
		def, ok := spec.RawDefinitions[name]
		if !ok {
			return nil
		}
		props, _ := def["properties"].(map[string]interface{})
		return props
	}
	if props, ok := schema["properties"].(map[string]interface{}); ok && len(props) > 0 {
		return props
	}
	if t, _ := schema["type"].(string); t == "array" {
		items, _ := schema["items"].(map[string]interface{})
		if len(items) == 0 {
			return nil
		}
		if props, ok := items["properties"].(map[string]interface{}); ok && len(props) > 0 {
			return props
		}
		if name := resolveMcpSchemaRef(items); name != "" {
			if def, ok := spec.RawDefinitions[name]; ok {
				props, _ := def["properties"].(map[string]interface{})
				return props
			}
		}
	}
	return nil
}

func resolveMcpSchemaRef(schema map[string]interface{}) string {
	if len(schema) == 0 {
		return ""
	}
	ref, ok := schema["$ref"].(string)
	if !ok || strings.TrimSpace(ref) == "" {
		return ""
	}
	ref = strings.TrimSpace(ref)
	if idx := strings.LastIndex(ref, "/"); idx >= 0 {
		return ref[idx+1:]
	}
	return ref
}

func detectMcpPropertyType(prop mcpSwaggerProperty) string {
	if t := strings.TrimSpace(prop.Type); t != "" {
		if strings.EqualFold(t, "array") && len(prop.Items) > 0 {
			if itemType, ok := prop.Items["type"].(string); ok && strings.TrimSpace(itemType) != "" && !strings.EqualFold(itemType, "object") && !strings.EqualFold(itemType, "array") {
				return "[]" + strings.TrimSpace(itemType)
			}
		}
		return t
	}
	if strings.TrimSpace(prop.Ref) != "" {
		return "json"
	}
	return "string"
}
