package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/abtme/terraform-provider-cyberpanel/internal/client"
)

// ═══════════════════════════════════════════════════════════════════════════
// USER
// ═══════════════════════════════════════════════════════════════════════════

var _ resource.Resource                = &UserResource{}
var _ resource.ResourceWithImportState = &UserResource{}

func NewUserResource() resource.Resource { return &UserResource{} }

type UserResource struct{ client *client.Client }

type UserResourceModel struct {
	ID            types.String `tfsdk:"id"`
	UserName      types.String `tfsdk:"username"`
	FirstName     types.String `tfsdk:"first_name"`
	LastName      types.String `tfsdk:"last_name"`
	Email         types.String `tfsdk:"email"`
	Password      types.String `tfsdk:"password"`
	Package       types.String `tfsdk:"package"`
	WebsitesLimit types.Int64  `tfsdk:"websites_limit"`
}

func (r *UserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (r *UserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a CyberPanel user account.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"username":       schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"first_name":     schema.StringAttribute{Required: true},
			"last_name":      schema.StringAttribute{Required: true},
			"email":          schema.StringAttribute{Required: true},
			"password":       schema.StringAttribute{Required: true, Sensitive: true},
			"package":        schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("Default")},
			"websites_limit": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1)},
		},
	}
}

func (r *UserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan UserResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.CreateUser(
		plan.FirstName.ValueString(), plan.LastName.ValueString(),
		plan.Email.ValueString(), plan.UserName.ValueString(),
		plan.Password.ValueString(), plan.Package.ValueString(),
		int(plan.WebsitesLimit.ValueInt64()),
	); err != nil {
		resp.Diagnostics.AddError("Error creating CyberPanel user", err.Error())
		return
	}
	plan.ID = plan.UserName
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state UserResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	u, err := r.client.GetUser(state.UserName.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading CyberPanel user", err.Error())
		return
	}
	if u == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	state.Email = types.StringValue(u["email"])
	state.FirstName = types.StringValue(u["firstName"])
	state.LastName = types.StringValue(u["lastName"])
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan UserResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state UserResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteUser(state.UserName.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting CyberPanel user", err.Error())
	}
}

func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import by username — Read will populate remaining fields.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), req.ID)...)
}

// ═══════════════════════════════════════════════════════════════════════════
// WEBSITE
// ═══════════════════════════════════════════════════════════════════════════

var _ resource.Resource                = &WebsiteResource{}
var _ resource.ResourceWithImportState = &WebsiteResource{}

func NewWebsiteResource() resource.Resource { return &WebsiteResource{} }

type WebsiteResource struct{ client *client.Client }

type WebsiteResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Domain        types.String `tfsdk:"domain"`
	OwnerEmail    types.String `tfsdk:"owner_email"`
	OwnerPassword types.String `tfsdk:"owner_password"`
	Package       types.String `tfsdk:"package"`
	Owner         types.String `tfsdk:"owner"`
	PHPVersion    types.String `tfsdk:"php_version"`
	SSL           types.Int64  `tfsdk:"ssl"`
}

func (r *WebsiteResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_website"
}

func (r *WebsiteResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a website in CyberPanel.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"domain":         schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"owner_email":    schema.StringAttribute{Required: true},
			"owner_password": schema.StringAttribute{Required: true, Sensitive: true, MarkdownDescription: "Password for the website owner account.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"package":        schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("Default")},
			"owner":          schema.StringAttribute{Required: true, MarkdownDescription: "CyberPanel username who owns this website.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"php_version":    schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("PHP 8.1"), MarkdownDescription: "PHP version string e.g. `PHP 8.1`, `PHP 8.2`."},
			"ssl": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				MarkdownDescription: "Set to `1` to issue SSL on creation.",
			},
		},
	}
}

func (r *WebsiteResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *WebsiteResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WebsiteResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.CreateWebsite(
		plan.Domain.ValueString(), plan.OwnerEmail.ValueString(),
		plan.Package.ValueString(), plan.Owner.ValueString(),
		plan.OwnerPassword.ValueString(), plan.PHPVersion.ValueString(),
		int(plan.SSL.ValueInt64()),
	); err != nil {
		resp.Diagnostics.AddError("Error creating website", err.Error())
		return
	}
	plan.ID = plan.Domain
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WebsiteResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WebsiteResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	w, err := r.client.GetWebsite(state.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading website", err.Error())
		return
	}
	if w == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	state.Package = types.StringValue(w["package"])
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *WebsiteResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan WebsiteResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *WebsiteResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state WebsiteResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteWebsite(state.Domain.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting website", err.Error())
	}
}

func (r *WebsiteResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import by domain name.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), req.ID)...)
}

// ═══════════════════════════════════════════════════════════════════════════
// DNS RECORD
// ═══════════════════════════════════════════════════════════════════════════

var _ resource.Resource = &DNSRecordResource{}

func NewDNSRecordResource() resource.Resource { return &DNSRecordResource{} }

type DNSRecordResource struct{ client *client.Client }

type DNSRecordResourceModel struct {
	ID      types.String `tfsdk:"id"`
	Domain  types.String `tfsdk:"domain"`
	Name    types.String `tfsdk:"name"`
	Type    types.String `tfsdk:"type"`
	Content types.String `tfsdk:"content"`
	TTL     types.Int64  `tfsdk:"ttl"`
}

func (r *DNSRecordResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns_record"
}

func (r *DNSRecordResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a DNS record in CyberPanel (PowerDNS).",
		Attributes: map[string]schema.Attribute{
			"id":      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"domain":  schema.StringAttribute{Required: true, MarkdownDescription: "The PowerDNS zone name (base/parent domain, e.g. `example.com`). This is the zone that CyberPanel manages, not necessarily the website subdomain.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"name":    schema.StringAttribute{Required: true, MarkdownDescription: "DNS record name.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"type":    schema.StringAttribute{Required: true, MarkdownDescription: "Record type: A, AAAA, CNAME, MX, TXT, etc.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"content": schema.StringAttribute{Required: true, MarkdownDescription: "Record value."},
			"ttl":     schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(3600)},
		},
	}
}

func (r *DNSRecordResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *DNSRecordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DNSRecordResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.CreateDNSRecord(plan.Domain.ValueString(), plan.Name.ValueString(), plan.Type.ValueString(), plan.Content.ValueString(), int(plan.TTL.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error creating DNS record", err.Error())
		return
	}
	plan.ID = types.StringValue(fmt.Sprintf("%s/%s/%s", plan.Domain.ValueString(), plan.Name.ValueString(), plan.Type.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DNSRecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DNSRecordResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *DNSRecordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DNSRecordResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_ = r.client.DeleteDNSRecord(state.Domain.ValueString(), state.Name.ValueString(), state.Type.ValueString())
	if err := r.client.CreateDNSRecord(plan.Domain.ValueString(), plan.Name.ValueString(), plan.Type.ValueString(), plan.Content.ValueString(), int(plan.TTL.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error updating DNS record", err.Error())
		return
	}
	plan.ID = state.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DNSRecordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DNSRecordResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.client.DeleteDNSRecord(state.Domain.ValueString(), state.Name.ValueString(), state.Type.ValueString())
}

// ═══════════════════════════════════════════════════════════════════════════
// DATABASE
// ═══════════════════════════════════════════════════════════════════════════

var _ resource.Resource                = &DatabaseResource{}
var _ resource.ResourceWithImportState = &DatabaseResource{}

func NewDatabaseResource() resource.Resource { return &DatabaseResource{} }

type DatabaseResource struct{ client *client.Client }

type DatabaseResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Domain     types.String `tfsdk:"domain"`
	DBName     types.String `tfsdk:"db_name"`
	DBUser     types.String `tfsdk:"db_user"`
	DBPassword types.String `tfsdk:"db_password"`
	Owner      types.String `tfsdk:"owner"`
}

func (r *DatabaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database"
}

func (r *DatabaseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a database in CyberPanel.",
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"domain":      schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"db_name":     schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"db_user":     schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"db_password": schema.StringAttribute{Required: true, Sensitive: true},
			"owner":       schema.StringAttribute{Required: true, MarkdownDescription: "CyberPanel username who owns this database.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *DatabaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *DatabaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DatabaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.CreateDatabase(plan.Domain.ValueString(), plan.DBName.ValueString(), plan.DBUser.ValueString(), plan.DBPassword.ValueString(), plan.Owner.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error creating database", err.Error())
		return
	}
	plan.ID = types.StringValue(fmt.Sprintf("%s/%s", plan.Domain.ValueString(), plan.DBName.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DatabaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DatabaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *DatabaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DatabaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DatabaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DatabaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteDatabase(state.DBName.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting database", err.Error())
	}
}

func (r *DatabaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import by "domain/db_name".
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

// ═══════════════════════════════════════════════════════════════════════════
// EMAIL ACCOUNT
// ═══════════════════════════════════════════════════════════════════════════

var _ resource.Resource = &EmailAccountResource{}

func NewEmailAccountResource() resource.Resource { return &EmailAccountResource{} }

type EmailAccountResource struct{ client *client.Client }

type EmailAccountResourceModel struct {
	ID       types.String `tfsdk:"id"`
	Domain   types.String `tfsdk:"domain"`
	MailUser types.String `tfsdk:"mail_user"`
	Password types.String `tfsdk:"password"`
}

func (r *EmailAccountResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_email_account"
}

func (r *EmailAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an email account in CyberPanel.",
		Attributes: map[string]schema.Attribute{
			"id":        schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"domain":    schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"mail_user": schema.StringAttribute{Required: true, MarkdownDescription: "Mailbox name (the part before the @).", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"password":  schema.StringAttribute{Required: true, Sensitive: true},
		},
	}
}

func (r *EmailAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *EmailAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan EmailAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.CreateEmailAccount(plan.Domain.ValueString(), plan.MailUser.ValueString(), plan.Password.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error creating email account", err.Error())
		return
	}
	plan.ID = types.StringValue(fmt.Sprintf("%s@%s", plan.MailUser.ValueString(), plan.Domain.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *EmailAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state EmailAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *EmailAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan EmailAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *EmailAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state EmailAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteEmailAccount(state.Domain.ValueString(), state.MailUser.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting email account", err.Error())
	}
}

// ═══════════════════════════════════════════════════════════════════════════
// SSL
// ═══════════════════════════════════════════════════════════════════════════

var _ resource.Resource = &SSLResource{}

func NewSSLResource() resource.Resource { return &SSLResource{} }

type SSLResource struct{ client *client.Client }

type SSLResourceModel struct {
	ID     types.String `tfsdk:"id"`
	Domain types.String `tfsdk:"domain"`
}

func (r *SSLResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssl"
}

func (r *SSLResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Issues a Let's Encrypt SSL certificate for a CyberPanel website.",
		Attributes: map[string]schema.Attribute{
			"id":     schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"domain": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *SSLResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *SSLResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SSLResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.IssueSSL(plan.Domain.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error issuing SSL certificate", err.Error())
		return
	}
	plan.ID = plan.Domain
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SSLResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SSLResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *SSLResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan SSLResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *SSLResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// CyberPanel does not expose a deleteSSL API endpoint.
}

// ═══════════════════════════════════════════════════════════════════════════
// BACKUP
// ═══════════════════════════════════════════════════════════════════════════

var _ resource.Resource = &BackupResource{}

func NewBackupResource() resource.Resource { return &BackupResource{} }

type BackupResource struct{ client *client.Client }

type BackupResourceModel struct {
	ID      types.String `tfsdk:"id"`
	Website types.String `tfsdk:"website"`
}

func (r *BackupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_backup"
}

func (r *BackupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Triggers a CyberPanel website backup on every apply.",
		Attributes: map[string]schema.Attribute{
			"id":      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"website": schema.StringAttribute{Required: true, MarkdownDescription: "Domain name of the website to back up.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *BackupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *BackupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan BackupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.CreateBackup(plan.Website.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error creating backup", err.Error())
		return
	}
	plan.ID = plan.Website
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *BackupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state BackupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *BackupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan BackupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *BackupResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// Backups are immutable snapshots — not deleted by Terraform.
}
