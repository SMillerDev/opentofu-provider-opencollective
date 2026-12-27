// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/SMillerDev/opentofu-provider-opencollective/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &CollectiveMembersDataSource{}
	_ datasource.DataSourceWithConfigure = &CollectiveMembersDataSource{}
)

func NewCollectiveMembersDataSource() datasource.DataSource {
	return &CollectiveMembersDataSource{}
}

// CollectiveMembersDataSource lists the members of a collective.
type CollectiveMembersDataSource struct {
	client *client.Client
}

// CollectiveMembersDataSourceModel describes the data source data model.
type CollectiveMembersDataSourceModel struct {
	CollectiveID types.String `tfsdk:"collective_id"`
	Roles        types.Set    `tfsdk:"roles"`
	Members      types.List   `tfsdk:"members"`
}

var collectiveMemberAttrTypes = map[string]attr.Type{
	"id":                types.StringType,
	"status":            types.StringType,
	"role":              types.StringType,
	"member_account_id": types.StringType,
	"member_slug":       types.StringType,
	"member_name":       types.StringType,
	"member_type":       types.StringType,
	"description":       types.StringType,
	"since":             types.StringType,
	"social_links":      types.ListType{ElemType: types.ObjectType{AttrTypes: socialLinkAttrTypes}},
}

func (d *CollectiveMembersDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_collective_members"
}

func (d *CollectiveMembersDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the members of an Open Collective collective: its team, backers, contributors, host and so on. " +
			"An account that holds several roles appears once per role.\n\n" +
			"Pending invitations are only included when the provider's `personal_token` belongs to an admin of the collective.",

		Attributes: map[string]schema.Attribute{
			"collective_id": schema.StringAttribute{
				MarkdownDescription: "Public ID of the collective, e.g. `data.opencollective_collective.example.id`.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"roles": schema.SetAttribute{
				MarkdownDescription: "Only return members with one of these roles. Defaults to all roles. Valid roles are " +
					rolesMarkdown(client.MemberRoles) + ".",
				ElementType: types.StringType,
				Optional:    true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(stringvalidator.OneOf(client.MemberRoles...)),
				},
			},
			"members": schema.ListNestedAttribute{
				MarkdownDescription: "Members of the collective. Pending invitations come first, then members in the order they joined.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Public ID of the membership or invitation.",
							Computed:            true,
						},
						"status": schema.StringAttribute{
							MarkdownDescription: "`INVITED` for a pending invitation, `ACTIVE` otherwise.",
							Computed:            true,
						},
						"role": schema.StringAttribute{
							MarkdownDescription: "Role of the member, e.g. `ADMIN` or `BACKER`.",
							Computed:            true,
						},
						"member_account_id": schema.StringAttribute{
							MarkdownDescription: "Public ID of the member's account. Null, like the other `member_*` attributes and `social_links`, when the API hides the account (e.g. because it was deleted).",
							Computed:            true,
						},
						"member_slug": schema.StringAttribute{
							MarkdownDescription: "Slug of the member's account.",
							Computed:            true,
						},
						"member_name": schema.StringAttribute{
							MarkdownDescription: "Public name of the member's account.",
							Computed:            true,
						},
						"member_type": schema.StringAttribute{
							MarkdownDescription: "Type of the member's account, e.g. `INDIVIDUAL` or `ORGANIZATION`.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Description of the member's role.",
							Computed:            true,
						},
						"since": schema.StringAttribute{
							MarkdownDescription: "Date the membership started (RFC 3339).",
							Computed:            true,
						},
						"social_links": schema.ListNestedAttribute{
							MarkdownDescription: "Links to the member's profiles on other platforms.",
							Computed:            true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"type": schema.StringAttribute{
										MarkdownDescription: "Platform type, e.g. `GITHUB` or `WEBSITE`.",
										Computed:            true,
									},
									"url": schema.StringAttribute{
										MarkdownDescription: "URL of the profile.",
										Computed:            true,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *CollectiveMembersDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.client = c
}

func (d *CollectiveMembersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data CollectiveMembersDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var roles []string
	if !data.Roles.IsNull() {
		resp.Diagnostics.Append(data.Roles.ElementsAs(ctx, &roles, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	collectiveID := data.CollectiveID.ValueString()
	tflog.Debug(ctx, "listing collective members", map[string]any{"collective_id": collectiveID, "roles": roles})

	memberships, err := d.client.ListMemberships(ctx, collectiveID, roles)
	if errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Collective not found", fmt.Sprintf("No collective matched id %q.", collectiveID))
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to list collective members", fmt.Sprintf("Listing members of collective %q failed: %s", collectiveID, err))
		return
	}

	members := make([]attr.Value, 0, len(memberships))
	for _, m := range memberships {
		obj, diags := memberObject(m)
		resp.Diagnostics.Append(diags...)
		members = append(members, obj)
	}

	list, diags := types.ListValue(types.ObjectType{AttrTypes: collectiveMemberAttrTypes}, members)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Members = list

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// memberObject converts a membership to a members list element. Account
// attributes are null when the API hides the member account.
func memberObject(m client.MemberDetails) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics

	values := map[string]attr.Value{
		"id":                types.StringValue(m.ID),
		"status":            types.StringValue(m.Status),
		"role":              types.StringValue(m.Role),
		"description":       types.StringPointerValue(m.Description),
		"since":             types.StringPointerValue(m.Since),
		"member_account_id": types.StringNull(),
		"member_slug":       types.StringNull(),
		"member_name":       types.StringNull(),
		"member_type":       types.StringNull(),
		"social_links":      types.ListNull(types.ObjectType{AttrTypes: socialLinkAttrTypes}),
	}

	if a := m.Account; a != nil {
		values["member_account_id"] = types.StringValue(a.ID)
		values["member_slug"] = types.StringValue(a.Slug)
		values["member_name"] = types.StringPointerValue(a.Name)
		values["member_type"] = types.StringValue(a.Type)

		links, d := socialLinksList(a.SocialLinks)
		diags.Append(d...)
		values["social_links"] = links
	}

	obj, d := types.ObjectValue(collectiveMemberAttrTypes, values)
	diags.Append(d...)

	return obj, diags
}

// rolesMarkdown formats roles as a comma-separated list of code spans.
func rolesMarkdown(roles []string) string {
	out := ""
	for i, r := range roles {
		if i > 0 {
			out += ", "
		}
		out += "`" + r + "`"
	}

	return out
}
