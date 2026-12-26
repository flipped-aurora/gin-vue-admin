package response

import "github.com/flipped-aurora/gin-vue-admin/server/config"

type McpManifestParameter struct {
	Name        string         `json:"name"`
	Flag        string         `json:"flag"`
	Type        string         `json:"type"`
	Required    bool           `json:"required"`
	Description string         `json:"description"`
	Location    string         `json:"location"`
	Field       string         `json:"field"`
	Format      string         `json:"format,omitempty"`
	Enum        []any          `json:"enum,omitempty"`
	Default     any            `json:"default,omitempty"`
	Example     any            `json:"example,omitempty"`
	Schema      map[string]any `json:"schema,omitempty"`
}

type McpManifestResponseField struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CallerCapabilityUser struct {
	ID            uint   `json:"id"`
	Username      string `json:"username"`
	MultiRole     bool   `json:"multiRole"`
	AuthorityIDs  []uint `json:"authorityIds"`
	IsAdmin       bool   `json:"isAdmin"`
	CanStartMcp   bool   `json:"canStartMcp"`
	CanRestartMcp bool   `json:"canRestartMcp"`
}

type CallerCapabilityConnection struct {
	McpURL     string `json:"mcpUrl"`
	Transport  string `json:"transport"`
	AuthHeader string `json:"authHeader"`
}

type CallerCapabilityModule struct {
	Name          string `json:"name"`
	Label         string `json:"label"`
	ApiCount      int    `json:"apiCount"`
	ReadOnlyCount int    `json:"readOnlyCount"`
	WriteCount    int    `json:"writeCount"`
}

type CallerCapabilityFeatures struct {
	ManagedConfig bool `json:"managedConfig"`
	SsoTicket     bool `json:"ssoTicket"`
	MultiRole     bool `json:"multiRole"`
	DataScope     bool `json:"dataScope"`
}

type CallerCapabilityCommand struct {
	CommandName      string                     `json:"commandName"`
	ApiID            uint                       `json:"apiId"`
	ApiGroup         string                     `json:"apiGroup"`
	Method           string                     `json:"method"`
	Path             string                     `json:"path"`
	Summary          string                     `json:"summary"`
	Description      string                     `json:"description,omitempty"`
	ContentType      string                     `json:"contentType,omitempty"`
	Title            string                     `json:"title,omitempty"`
	ReadOnly         bool                       `json:"readOnly"`
	Destructive      bool                       `json:"destructive"`
	Idempotent       bool                       `json:"idempotent"`
	OpenWorld        bool                       `json:"openWorld"`
	RiskLevel        string                     `json:"riskLevel"`
	RequiresApproval bool                       `json:"requiresApproval"`
	Parameters       []McpManifestParameter     `json:"parameters,omitempty"`
	Response         []McpManifestResponseField `json:"response,omitempty"`
	ExampleParams    map[string]any             `json:"exampleParams,omitempty"`
}

type CallerCapabilityCatalog struct {
	CatalogVersion    string                      `json:"catalogVersion"`
	PermissionVersion string                      `json:"permissionVersion"`
	Edition           string                      `json:"edition,omitempty"`
	ServerVersion     string                      `json:"serverVersion,omitempty"`
	Features          *CallerCapabilityFeatures   `json:"features,omitempty"`
	User              CallerCapabilityUser        `json:"user"`
	Connection        CallerCapabilityConnection  `json:"connection"`
	StaticToolPolicy  *config.MCPStaticToolPolicy `json:"staticToolPolicy,omitempty"`
	Modules           []CallerCapabilityModule    `json:"modules"`
	Commands          []CallerCapabilityCommand   `json:"commands"`
}
