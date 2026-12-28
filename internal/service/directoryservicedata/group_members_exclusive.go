// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryservicedata

import (
	"context"
	"strings"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/directoryservicedata"
	awstypes "github.com/aws/aws-sdk-go-v2/service/directoryservicedata/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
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
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_directoryservicedata_group_members_exclusive", name="Group Members Exclusive")
// @IdentityAttribute("directory_id")
// @IdentityAttribute("group_name")
// @IdentityAttribute("member_realm", optional="true")
// @ImportIDHandler("groupMembersExclusiveImportID")
// @Testing(hasNoPreExistingResource=true)
// @Testing(generator=false)
// @Testing(checkDestroyNoop=true)
// @Testing(domainTfVar="directoryDomain")
// @Testing(importStateIdAttributes="directory_id;group_name", importStateIdAttributesSep="flex.ResourceIdSeparator")
// @Testing(preCheck="github.com/hashicorp/terraform-provider-aws/internal/acctest;acctest.PreCheckDirectoryService")
func newGroupMembersExclusiveResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &groupMembersExclusiveResource{}

	r.SetDefaultCreateTimeout(5 * time.Minute)
	r.SetDefaultUpdateTimeout(5 * time.Minute)

	return r, nil
}

const (
	groupMembersExclusiveResourceIDPartCount          = 2
	groupMembersExclusiveResourceIDPartCountWithRealm = 3
	groupMembersExclusiveImportIDFormat               = "<directory_id>,<group_name>[,<member_realm>]"
)

type groupMembersExclusiveResource struct {
	framework.ResourceWithModel[groupMembersExclusiveResourceModel]
	framework.WithImportByIdentity
	framework.WithNoOpDelete
	framework.WithTimeouts
}

func (r *groupMembersExclusiveResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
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
			names.AttrGroupName: schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					stringvalidator.RegexMatches(regexache.MustCompile(`^[^:;|=+"*?<>/\\,\[\]@]+$`), "must not contain any of the following characters: : ; | = + \" * ? < > / \\ , [ ] @"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"member_names": schema.SetAttribute{
				CustomType:  fwtypes.SetOfStringType,
				ElementType: types.StringType,
				Required:    true,
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(
						stringvalidator.LengthBetween(1, 63),
						stringvalidator.RegexMatches(regexache.MustCompile(`^[^:;|=+"*?<>/\\,\[\]@]+$`), "must not contain any of the following characters: : ; | = + \" * ? < > / \\ , [ ] @"),
					),
				},
			},
			// ListGroupMembers returns the members of one realm at a time, so
			// ownership is exclusive per realm. Null means the directory's own domain.
			"member_realm": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 255),
					stringvalidator.RegexMatches(regexache.MustCompile(`^([0-9A-Za-z]+[.-])+[0-9A-Za-z]+\.?$`), "must be a valid domain name"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
			}),
		},
	}
}

func (r *groupMembersExclusiveResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan groupMembersExclusiveResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.syncMembers(ctx, plan, r.CreateTimeout(ctx, plan.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, plan.resourceID())
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *groupMembersExclusiveResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().DirectoryServiceDataClient(ctx)

	var state groupMembersExclusiveResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	members, err := findGroupMembersByThreePartKey(ctx, conn, state.DirectoryID.ValueString(), state.GroupName.ValueString(), state.MemberRealm.ValueString())

	if retry.NotFound(err) {
		smerr.AddOne(ctx, &resp.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err), smerr.ID, state.resourceID())
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, state.resourceID())
		return
	}

	configured := fwflex.ExpandFrameworkStringValueSet(ctx, state.MemberNames)
	state.MemberNames = fwflex.FlattenFrameworkStringValueSetOfStringLegacy(ctx, refreshMemberNames(configured, members))

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *groupMembersExclusiveResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan groupMembersExclusiveResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.syncMembers(ctx, plan, r.UpdateTimeout(ctx, plan.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, plan.resourceID())
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

// syncMembers adds the configured members that are missing from the group, then
// removes the members that aren't configured. It compares with the live members
// rather than prior state, so members added outside Terraform are removed.
func (r *groupMembersExclusiveResource) syncMembers(ctx context.Context, plan groupMembersExclusiveResourceModel, timeout time.Duration) error {
	conn := r.Meta().DirectoryServiceDataClient(ctx)
	deadline := time.Now().Add(timeout)
	directoryID, groupName, memberRealm := plan.DirectoryID.ValueString(), plan.GroupName.ValueString(), plan.MemberRealm.ValueString()

	// A group created moments earlier may not have replicated yet.
	have, err := tfresource.RetryWhenNotFound(ctx, timeout, func(ctx context.Context) ([]awstypes.Member, error) {
		return findGroupMembersByThreePartKey(ctx, conn, directoryID, groupName, memberRealm)
	})
	if err != nil {
		return smarterr.NewError(err)
	}

	add, remove := diffMemberNames(have, fwflex.ExpandFrameworkStringValueSet(ctx, plan.MemberNames))

	for _, memberName := range add {
		input := directoryservicedata.AddGroupMemberInput{
			ClientToken: aws.String(create.UniqueId(ctx)),
			DirectoryId: aws.String(directoryID),
			GroupName:   aws.String(groupName),
			MemberName:  aws.String(memberName),
			MemberRealm: fwflex.StringFromFramework(ctx, plan.MemberRealm),
		}

		err := addGroupMember(ctx, conn, &input, time.Until(deadline))
		// Another writer added the member after it was listed.
		if errs.IsA[*awstypes.ConflictException](err) {
			continue
		}
		if err != nil {
			return smarterr.Errorf("adding %s: %w", memberName, err)
		}
	}

	for _, memberName := range remove {
		input := directoryservicedata.RemoveGroupMemberInput{
			ClientToken: aws.String(create.UniqueId(ctx)),
			DirectoryId: aws.String(directoryID),
			GroupName:   aws.String(groupName),
			MemberName:  aws.String(memberName),
			MemberRealm: fwflex.StringFromFramework(ctx, plan.MemberRealm),
		}

		_, err := conn.RemoveGroupMember(ctx, &input)
		if errs.IsA[*awstypes.ResourceNotFoundException](err) {
			continue
		}
		if err != nil {
			return smarterr.Errorf("removing %s: %w", memberName, err)
		}
	}

	return nil
}

// diffMemberNames returns the names to add to and remove from a group so that
// its members are those in want, ignoring letter case.
func diffMemberNames(have []awstypes.Member, want []string) (add, remove []string) {
	for _, name := range want {
		if findMemberBySAMAccountName(have, name) == nil {
			add = append(add, name)
		}
	}

	for _, member := range have {
		if name := aws.ToString(member.SAMAccountName); !containsFold(want, name) {
			remove = append(remove, name)
		}
	}

	return add, remove
}

// refreshMemberNames returns the names of the group's members. A name that is
// already configured keeps its configured letter case, so that a difference in
// case doesn't cause a diff.
func refreshMemberNames(configured []string, members []awstypes.Member) []string {
	var result []string
	for _, name := range configured {
		if findMemberBySAMAccountName(members, name) != nil {
			result = append(result, name)
		}
	}

	for _, member := range members {
		if name := aws.ToString(member.SAMAccountName); !containsFold(configured, name) {
			result = append(result, name)
		}
	}

	return result
}

func containsFold(names []string, name string) bool {
	for _, v := range names {
		if strings.EqualFold(v, name) {
			return true
		}
	}

	return false
}

type groupMembersExclusiveResourceModel struct {
	framework.WithRegionModel
	DirectoryID types.String        `tfsdk:"directory_id"`
	GroupName   types.String        `tfsdk:"group_name"`
	MemberNames fwtypes.SetOfString `tfsdk:"member_names"`
	MemberRealm types.String        `tfsdk:"member_realm"`
	Timeouts    timeouts.Value      `tfsdk:"timeouts"`
}

func (m groupMembersExclusiveResourceModel) resourceID() string {
	parts := []string{m.DirectoryID.ValueString(), m.GroupName.ValueString()}
	if v := m.MemberRealm.ValueString(); v != "" {
		parts = append(parts, v)
	}

	return strings.Join(parts, intflex.ResourceIdSeparator)
}

var (
	_ inttypes.ImportIDParser = groupMembersExclusiveImportID{}
)

type groupMembersExclusiveImportID struct{}

func (groupMembersExclusiveImportID) Parse(id string) (string, map[string]any, error) {
	parts := strings.Split(id, intflex.ResourceIdSeparator)
	if len(parts) != groupMembersExclusiveResourceIDPartCount && len(parts) != groupMembersExclusiveResourceIDPartCountWithRealm {
		return "", nil, smarterr.Errorf("unexpected import ID %q: expected format %s", id, groupMembersExclusiveImportIDFormat)
	}
	for _, part := range parts {
		if part == "" {
			return "", nil, smarterr.Errorf("unexpected import ID %q: expected format %s with no empty parts", id, groupMembersExclusiveImportIDFormat)
		}
	}

	result := map[string]any{
		"directory_id":      parts[0],
		names.AttrGroupName: parts[1],
	}
	if len(parts) == groupMembersExclusiveResourceIDPartCountWithRealm {
		result["member_realm"] = parts[2]
	}

	return id, result, nil
}
