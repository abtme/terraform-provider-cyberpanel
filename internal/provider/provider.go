package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/abtme/terraform-provider-cyberpanel/internal/client"
)

var _ provider.Provider = &CyberpanelProvider{}

type CyberpanelProvider struct{ version string }

type CyberpanelProviderModel struct {
	URL      types.String `tfsdk:"url"`
	AdminUser types.String `tfsdk:"admin_user"`
	AdminPass types.String `tfsdk:"admin_pass"`
	Insecure  types.Bool   `tfsdk:"insecure"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &CyberpanelProvider{version: version} }
}

func (p *CyberpanelProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cyberpanel"
	resp.Version = p.version
}

func (p *CyberpanelProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Terraform provider for CyberPanel — manage users, websites, DNS, databases, email, SSL, and backups via the CyberPanel REST API.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "CyberPanel base URL including port, e.g. `https://myserver.com:8090`. May also be set via `CYBERPANEL_URL`.",
			},
			"admin_user": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "CyberPanel admin username. May also be set via `CYBERPANEL_ADMIN_USER`.",
			},
			"admin_pass": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "CyberPanel admin password. May also be set via `CYBERPANEL_ADMIN_PASS`.",
			},
			"insecure": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Disable TLS certificate verification. Use when CyberPanel has a self-signed certificate.",
			},
		},
	}
}

func (p *CyberpanelProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config CyberpanelProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := os.Getenv("CYBERPANEL_URL")
	if !config.URL.IsNull() {
		url = config.URL.ValueString()
	}
	if url == "" {
		resp.Diagnostics.AddAttributeError(path.Root("url"), "Missing CyberPanel URL", "Set the url attribute or CYBERPANEL_URL env var.")
	}

	adminUser := os.Getenv("CYBERPANEL_ADMIN_USER")
	if !config.AdminUser.IsNull() {
		adminUser = config.AdminUser.ValueString()
	}
	if adminUser == "" {
		resp.Diagnostics.AddAttributeError(path.Root("admin_user"), "Missing CyberPanel admin user", "Set the admin_user attribute or CYBERPANEL_ADMIN_USER env var.")
	}

	adminPass := os.Getenv("CYBERPANEL_ADMIN_PASS")
	if !config.AdminPass.IsNull() {
		adminPass = config.AdminPass.ValueString()
	}
	if adminPass == "" {
		resp.Diagnostics.AddAttributeError(path.Root("admin_pass"), "Missing CyberPanel admin password", "Set the admin_pass attribute or CYBERPANEL_ADMIN_PASS env var.")
	}

	if resp.Diagnostics.HasError() {
		return
	}

	c := client.New(url, adminUser, adminPass, config.Insecure.ValueBool())
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *CyberpanelProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewUserResource,
		NewWebsiteResource,
		NewDNSRecordResource,
		NewDatabaseResource,
		NewEmailAccountResource,
		NewSSLResource,
		NewBackupResource,
	}
}

func (p *CyberpanelProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
