// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryservicedata

import (
	"context"
	"maps"
	"slices"

	"github.com/YakDriver/regexache"
	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/directoryservicedata"
	awstypes "github.com/aws/aws-sdk-go-v2/service/directoryservicedata/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_directoryservicedata_user", name="User")
// @IdentityAttribute("directory_id")
// @IdentityAttribute("sam_account_name")
// @ImportIDHandler("userImportID")
// @Testing(hasNoPreExistingResource=true)
// @Testing(generator=false)
// @Testing(domainTfVar="directoryDomain")
// @Testing(emailAddress="emailAddress")
// @Testing(importStateIdAttributes="directory_id;sam_account_name", importStateIdAttributesSep="flex.ResourceIdSeparator")
func newUserResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &userResource{}, nil
}

const (
	userResourceIDPartCount = 2
)

type userResource struct {
	framework.ResourceWithModel[userResourceModel]
	framework.WithImportByIdentity
}

func (r *userResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"directory_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexache.MustCompile(`^d-[0-9a-f]{10}$`), "must be a valid Directory Service directory ID"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"distinguished_name": schema.StringAttribute{
				Computed: true,
			},
			"email_address": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 256),
				},
			},
			// The API can disable a user but not enable one: only a password reset
			// does that. So true can't be honored, and null means "don't manage".
			names.AttrEnabled: schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.Bool{
					boolvalidator.Equals(false),
				},
			},
			"given_name": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
				},
			},
			"other_attributes": schema.MapAttribute{
				CustomType: fwtypes.MapOfStringType,
				Optional:   true,
				Validators: otherAttributesValidators(userOtherAttributeNames),
			},
			"realm": schema.StringAttribute{
				Computed: true,
			},
			"sam_account_name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 20),
					stringvalidator.RegexMatches(regexache.MustCompile(`^[\w\-.]+$`), "must contain only word characters, hyphens, and periods"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_principal_names": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringType,
				Optional:   true,
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"sid": schema.StringAttribute{
				Computed: true,
			},
			"surname": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
				},
			},
			"user_principal_name": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (r *userResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().DirectoryServiceDataClient(ctx)

	var plan userResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	directoryID, samAccountName := plan.DirectoryID.ValueString(), plan.SAMAccountName.ValueString()

	id := userResourceID(directoryID, samAccountName)

	var input directoryservicedata.CreateUserInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))

	_, err := conn.CreateUser(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	out, err := findUserByTwoPartKey(ctx, conn, directoryID, samAccountName)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Flatten(ctx, out, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	// Save the user first: if setting the other attributes fails, the user exists
	// and Terraform must know about it.
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
	if resp.Diagnostics.HasError() {
		return
	}

	if err := updateUserOtherAttributes(ctx, conn, plan, userResourceModel{}); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
	}
}

func (r *userResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().DirectoryServiceDataClient(ctx)

	var state userResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	// Only an import has no SID in state.
	importing := state.SID.IsNull()
	otherAttributes := state.managedOtherAttributes()
	if importing {
		otherAttributes = allUserOtherAttributeNames()
	}

	out, err := findUserByTwoPartKey(ctx, conn, state.DirectoryID.ValueString(), state.SAMAccountName.ValueString(), otherAttributes...)

	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, userResourceID(state.DirectoryID.ValueString(), state.SAMAccountName.ValueString()))
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	state.flattenOtherAttributes(ctx, out.OtherAttributes, importing)

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *userResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().DirectoryServiceDataClient(ctx)

	var plan, state userResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	id := userResourceID(plan.DirectoryID.ValueString(), plan.SAMAccountName.ValueString())

	diff, d := flex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		updateInputs := map[awstypes.UpdateType]*directoryservicedata.UpdateUserInput{}

		getUpdateInput := func(updateType awstypes.UpdateType) *directoryservicedata.UpdateUserInput {
			if input, ok := updateInputs[updateType]; ok {
				return input
			}

			input := &directoryservicedata.UpdateUserInput{
				DirectoryId:    plan.DirectoryID.ValueStringPointer(),
				SAMAccountName: plan.SAMAccountName.ValueStringPointer(),
				UpdateType:     updateType,
			}
			updateInputs[updateType] = input
			return input
		}

		// Choose the API operation based on whether an optional value is being added, removed, or replaced.
		updateType := func(planValue, stateValue types.String) awstypes.UpdateType {
			switch {
			case stateValue.IsNull():
				return awstypes.UpdateTypeAdd
			case planValue.IsNull():
				return awstypes.UpdateTypeRemove
			default:
				return awstypes.UpdateTypeReplace
			}
		}

		if !plan.EmailAddress.Equal(state.EmailAddress) {
			changeType := updateType(plan.EmailAddress, state.EmailAddress)
			input := getUpdateInput(changeType)

			input.EmailAddress = plan.EmailAddress.ValueStringPointer()
			if changeType == awstypes.UpdateTypeRemove {
				input.EmailAddress = state.EmailAddress.ValueStringPointer()
			}
		}

		if !plan.GivenName.Equal(state.GivenName) {
			changeType := updateType(plan.GivenName, state.GivenName)
			input := getUpdateInput(changeType)

			input.GivenName = plan.GivenName.ValueStringPointer()
			if changeType == awstypes.UpdateTypeRemove {
				input.GivenName = state.GivenName.ValueStringPointer()
			}
		}

		if !plan.Surname.Equal(state.Surname) {
			changeType := updateType(plan.Surname, state.Surname)
			input := getUpdateInput(changeType)

			input.Surname = plan.Surname.ValueStringPointer()
			if changeType == awstypes.UpdateTypeRemove {
				input.Surname = state.Surname.ValueStringPointer()
			}
		}

		for _, input := range updateInputs {
			_, err := conn.UpdateUser(ctx, input)
			if err != nil {
				smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
				return
			}
		}

		if err := updateUserOtherAttributes(ctx, conn, plan, state); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		// The only value that can be configured is false.
		if !plan.Enabled.IsUnknown() && !plan.Enabled.Equal(state.Enabled) {
			input := directoryservicedata.DisableUserInput{
				ClientToken:    aws.String(create.UniqueId(ctx)),
				DirectoryId:    plan.DirectoryID.ValueStringPointer(),
				SAMAccountName: plan.SAMAccountName.ValueStringPointer(),
			}

			if _, err := conn.DisableUser(ctx, &input); err != nil {
				smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
				return
			}
		}
	}

	out, err := findUserByTwoPartKey(ctx, conn, plan.DirectoryID.ValueString(), plan.SAMAccountName.ValueString())

	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Flatten(ctx, out, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *userResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().DirectoryServiceDataClient(ctx)

	var state userResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	input := directoryservicedata.DeleteUserInput{
		DirectoryId:    state.DirectoryID.ValueStringPointer(),
		SAMAccountName: state.SAMAccountName.ValueStringPointer(),
	}

	_, err := conn.DeleteUser(ctx, &input)
	if err != nil {
		if errs.IsA[*awstypes.ResourceNotFoundException](err) {
			return
		}

		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, userResourceID(state.DirectoryID.ValueString(), state.SAMAccountName.ValueString()))
		return
	}
}

// allUserOtherAttributeNames returns every attribute to request with a user.
func allUserOtherAttributeNames() []string {
	return append(slices.Clone(userOtherAttributeNames), servicePrincipalNameAttribute)
}

// updateUserOtherAttributes sets the attributes that differ between plan and
// state, and removes those that are only in state.
func updateUserOtherAttributes(ctx context.Context, conn *directoryservicedata.Client, plan, state userResourceModel) error {
	want := stringAttributeValues(expandOtherAttributes(plan.OtherAttributes))
	if v := flex.ExpandFrameworkStringValueSet(ctx, plan.ServicePrincipalNames); len(v) > 0 {
		want[servicePrincipalNameAttribute] = &awstypes.AttributeValueMemberSS{Value: v}
	}

	managed := uniqueAttributeNames(plan.managedOtherAttributes(), state.managedOtherAttributes())
	if len(managed) == 0 {
		return nil
	}

	directoryID, samAccountName := plan.DirectoryID.ValueString(), plan.SAMAccountName.ValueString()
	out, err := findUserByTwoPartKey(ctx, conn, directoryID, samAccountName, managed...)
	if err != nil {
		return smarterr.NewError(err)
	}

	for updateType, attributes := range otherAttributeUpdates(out.OtherAttributes, want, managed) {
		input := directoryservicedata.UpdateUserInput{
			ClientToken:     aws.String(create.UniqueId(ctx)),
			DirectoryId:     aws.String(directoryID),
			OtherAttributes: attributes,
			SAMAccountName:  aws.String(samAccountName),
			UpdateType:      updateType,
		}

		if _, err := conn.UpdateUser(ctx, &input); err != nil {
			return smarterr.NewError(err)
		}
	}

	return nil
}

// findUserByTwoPartKey returns a user with the named other attributes, which the
// API leaves out unless they're requested.
func findUserByTwoPartKey(ctx context.Context, conn *directoryservicedata.Client, directoryID, samAccountName string, otherAttributes ...string) (*directoryservicedata.DescribeUserOutput, error) {
	input := directoryservicedata.DescribeUserInput{
		DirectoryId:     aws.String(directoryID),
		OtherAttributes: otherAttributes,
		SAMAccountName:  aws.String(samAccountName),
	}

	out, err := conn.DescribeUser(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}
	if out == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}
	return out, nil
}

type userResourceModel struct {
	framework.WithRegionModel
	DirectoryID           types.String        `tfsdk:"directory_id"`
	DistinguishedName     types.String        `tfsdk:"distinguished_name"`
	EmailAddress          types.String        `tfsdk:"email_address"`
	Enabled               types.Bool          `tfsdk:"enabled"`
	GivenName             types.String        `tfsdk:"given_name"`
	OtherAttributes       fwtypes.MapOfString `tfsdk:"other_attributes" autoflex:"-"`
	Realm                 types.String        `tfsdk:"realm"`
	SAMAccountName        types.String        `tfsdk:"sam_account_name"`
	ServicePrincipalNames fwtypes.SetOfString `tfsdk:"service_principal_names" autoflex:"-"`
	SID                   types.String        `tfsdk:"sid"`
	Surname               types.String        `tfsdk:"surname"`
	UserPrincipalName     types.String        `tfsdk:"user_principal_name"`
}

// managedOtherAttributes returns the names of the other attributes that the
// model manages.
func (m userResourceModel) managedOtherAttributes() []string {
	names := slices.Sorted(maps.Keys(m.OtherAttributes.Elements()))
	if !m.ServicePrincipalNames.IsNull() {
		names = append(names, servicePrincipalNameAttribute)
	}

	return names
}

// flattenOtherAttributes refreshes the attributes that the model manages. With
// all set it takes every attribute that has a value, for an import or a list
// result, where nothing says yet which attributes the configuration manages.
func (m *userResourceModel) flattenOtherAttributes(ctx context.Context, attributes map[string]awstypes.AttributeValue, all bool) {
	m.OtherAttributes = refreshOtherAttributes(ctx, m.OtherAttributes, attributes, userOtherAttributeNames, all)

	servicePrincipalNames := flattenServicePrincipalNames(attributes)
	if (all && len(servicePrincipalNames) > 0) || (!all && !m.ServicePrincipalNames.IsNull()) {
		m.ServicePrincipalNames = flex.FlattenFrameworkStringValueSetOfStringLegacy(ctx, servicePrincipalNames)
	} else if all {
		m.ServicePrincipalNames = fwtypes.NewSetValueOfNull[types.String](ctx)
	}
}

var (
	_ inttypes.ImportIDParser = userImportID{}
)

type userImportID struct{}

func (userImportID) Parse(id string) (string, map[string]any, error) {
	parts, err := intflex.ExpandResourceId(id, userResourceIDPartCount, false)
	if err != nil {
		return "", nil, smarterr.NewError(err)
	}

	result := map[string]any{
		"directory_id":     parts[0],
		"sam_account_name": parts[1],
	}

	return id, result, nil
}

func userResourceID(directoryID, samAccountName string) string {
	id, _ := intflex.FlattenResourceId(
		[]string{directoryID, samAccountName},
		userResourceIDPartCount,
		false,
	)

	return id
}
