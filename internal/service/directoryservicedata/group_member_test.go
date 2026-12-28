// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryservicedata_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/directoryservice"
	awstypes "github.com/aws/aws-sdk-go-v2/service/directoryservicedata/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfdirectoryservicedata "github.com/hashicorp/terraform-provider-aws/internal/service/directoryservicedata"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccDirectoryServiceDataGroupMember_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	resourceName := "aws_directoryservicedata_group_member.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_basic(rName, domainName, groupName, userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
					resource.TestMatchResourceAttr(resourceName, "directory_id", regexache.MustCompile(`^d-[0-9a-f]{10}$`)),
					resource.TestCheckResourceAttr(resourceName, names.AttrGroupName, groupName),
					resource.TestCheckResourceAttr(resourceName, "member_name", userName),
					resource.TestCheckNoResourceAttr(resourceName, "member_realm"),
					resource.TestCheckResourceAttrPair(resourceName, "member_sid", "aws_directoryservicedata_user.test", "sid"),
					resource.TestCheckResourceAttr(resourceName, "member_type", string(awstypes.MemberTypeUser)),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "directory_id", names.AttrGroupName, "member_name"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
		},
	})
}

func TestAccDirectoryServiceDataGroupMember_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	resourceName := "aws_directoryservicedata_group_member.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_basic(rName, domainName, groupName, userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfdirectoryservicedata.ResourceGroupMember, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

// Deleting the group out of band removes the membership with it, so the next
// plan must recreate the membership rather than fail.
func TestAccDirectoryServiceDataGroupMember_disappears_group(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	resourceName := "aws_directoryservicedata_group_member.test"
	groupResourceName := "aws_directoryservicedata_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_basic(rName, domainName, groupName, userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfdirectoryservicedata.ResourceGroup, groupResourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(groupResourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccDirectoryServiceDataGroupMember_nestedGroup(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	parentName, childName := testAccGroupMemberNames(t)
	_, userName := testAccGroupMemberNames(t)
	resourceName := "aws_directoryservicedata_group_member.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_nestedGroup(rName, domainName, parentName, childName, userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrGroupName, parentName),
					resource.TestCheckResourceAttr(resourceName, "member_name", childName),
					resource.TestCheckResourceAttrPair(resourceName, "member_sid", "aws_directoryservicedata_group.child", "sid"),
					resource.TestCheckResourceAttr(resourceName, "member_type", string(awstypes.MemberTypeGroup)),
					// The user is in the child group only. Read must see direct members
					// only, or removing a direct membership would go unnoticed while a
					// nested one remains.
					testAccCheckGroupMemberNotFound(ctx, t, resourceName, userName),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "directory_id", names.AttrGroupName, "member_name"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "member_name",
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
		},
	})
}

// An explicit member_realm (here the directory's own domain, in a different
// letter case) and a member_name in a different letter case from the user's
// sAMAccountName must both match, and must not cause a diff after apply.
func TestAccDirectoryServiceDataGroupMember_caseInsensitive(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	resourceName := "aws_directoryservicedata_group_member.test"
	memberName, memberRealm := strings.ToUpper(userName), strings.ToUpper(domainName)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_memberRealm(rName, domainName, groupName, userName, memberName, memberRealm),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "member_name", memberName),
					resource.TestCheckResourceAttr(resourceName, "member_realm", memberRealm),
					resource.TestCheckResourceAttrPair(resourceName, "member_sid", "aws_directoryservicedata_user.test", "sid"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "directory_id", names.AttrGroupName, "member_name", "member_realm"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
		},
	})
}

// A second resource for a membership that already exists must fail with a
// pointer to import, rather than silently adopting it.
func TestAccDirectoryServiceDataGroupMember_alreadyMember(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_basic(rName, domainName, groupName, userName),
			},
			{
				Config:      testAccGroupMemberConfig_duplicate(rName, domainName, groupName, userName),
				ExpectError: regexache.MustCompile(`is already a member of`),
			},
		},
	})
}

// Deleting the user out of band removes the membership with it.
func TestAccDirectoryServiceDataGroupMember_disappears_member(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	resourceName := "aws_directoryservicedata_group_member.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:             testAccGroupMemberConfig_basic(rName, domainName, groupName, userName),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfdirectoryservicedata.ResourceUser, "aws_directoryservicedata_user.test"),
				),
			},
		},
	})
}

// Changing the member removes the old one from the group.
func TestAccDirectoryServiceDataGroupMember_memberReplaced(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	otherName := "g" + userName[1:]
	resourceName := "aws_directoryservicedata_group_member.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_names(rName, domainName, groupName, userName, groupName, userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
				),
			},
			{
				Config: testAccGroupMemberConfig_names(rName, domainName, groupName, userName, groupName, otherName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "member_name", otherName),
					resource.TestCheckResourceAttr(resourceName, "member_type", string(awstypes.MemberTypeGroup)),
					testAccCheckGroupMemberNotFound(ctx, t, resourceName, userName),
				),
			},
		},
	})
}

// A missing member or group must end in an error once the create timeout (30 seconds
// here) runs out.
func TestAccDirectoryServiceDataGroupMember_notFound(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccGroupMemberConfig_names(rName, domainName, groupName, userName, groupName, "tf-acc-no-such-user"),
				ExpectError: regexache.MustCompile(`ResourceNotFoundException|AccessDeniedException`),
			},
			{
				Config:      testAccGroupMemberConfig_names(rName, domainName, groupName, userName, "tf-acc-no-such-group", userName),
				ExpectError: regexache.MustCompile(`ResourceNotFoundException|AccessDeniedException`),
			},
		},
	})
}

// Terraform runs ten operations at a time by default, above the four writes a second
// that a Standard edition directory allows, so this also covers throttling.
func TestAccDirectoryServiceDataGroupMember_many(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_many(rName, domainName, groupName, userName, 12),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberCount(ctx, t, "aws_directoryservicedata_group.test", 12),
				),
			},
		},
	})
}

// Active Directory does not let a DomainLocal group into a Global group.
func TestAccDirectoryServiceDataGroupMember_invalidNesting(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccGroupMemberConfig_invalidNesting(rName, domainName, groupName, userName),
				ExpectError: regexache.MustCompile(`AddGroupMember`),
			},
		},
	})
}

// The groups that AWS creates to delegate permissions accept members, although they
// are outside the OU that Directory Service Data can otherwise write to.
func TestAccDirectoryServiceDataGroupMember_delegatedGroup(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	resourceName := "aws_directoryservicedata_group_member.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_names(rName, domainName, groupName, userName, "AWS Delegated Server Administrators", userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
				),
			},
		},
	})
}

// AWS keeps the domain-wide groups to itself.
func TestAccDirectoryServiceDataGroupMember_protectedGroup(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccGroupMemberConfig_names(rName, domainName, groupName, userName, "Domain Admins", userName),
				ExpectError: regexache.MustCompile(`AccessDeniedException|ResourceNotFoundException`),
			},
		},
	})
}

// Needs a shared directory, because the computer has to exist before the first step.
// No API deletes a computer, so it stays until the directory is destroyed.
func TestAccDirectoryServiceDataGroupMember_computer(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	directoryID := acctest.SkipIfEnvVarNotSet(t, envVarSharedDirectoryID)

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, _ := testAccGroupMemberNames(t)
	computerName := "TFACC" + strings.ToUpper(acctest.RandString(t, 8))
	resourceName := "aws_directoryservicedata_group_member.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupMemberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:    testAccGroupMemberConfig_computer(rName, domainName, groupName, computerName),
				PreConfig: func() { testAccCreateComputer(ctx, t, directoryID, computerName) },
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "member_type", string(awstypes.MemberTypeComputer)),
				),
			},
		},
	})
}

// The generated identity tests each create a directory. With a shared one, this covers
// the same ground for every resource: a provider in another Region, import by ID, and
// import by identity.
func TestAccDirectoryServiceDataGroupMember_regionOverride(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}
	acctest.SkipIfEnvVarNotSet(t, envVarSharedDirectoryID)

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_12_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMemberConfig_regionOverride(rName, domainName, groupName, userName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("aws_directoryservicedata_user.test", names.AttrRegion, acctest.Region()),
					resource.TestCheckResourceAttr("aws_directoryservicedata_group.test", names.AttrRegion, acctest.Region()),
					resource.TestCheckResourceAttr("aws_directoryservicedata_group_member.test", names.AttrRegion, acctest.Region()),
					resource.TestCheckResourceAttr("aws_directoryservicedata_group_members_exclusive.test", names.AttrRegion, acctest.Region()),
				),
			},
			{
				ResourceName:                         "aws_directoryservicedata_user.test",
				ImportState:                          true,
				ImportStateKind:                      resource.ImportCommandWithID,
				ImportStateIdFunc:                    acctest.CrossRegionAttrsImportStateIdFunc("aws_directoryservicedata_user.test", flex.ResourceIdSeparator, "directory_id", "sam_account_name"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
			{
				ResourceName:    "aws_directoryservicedata_user.test",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
			{
				ResourceName:                         "aws_directoryservicedata_group.test",
				ImportState:                          true,
				ImportStateKind:                      resource.ImportCommandWithID,
				ImportStateIdFunc:                    acctest.CrossRegionAttrsImportStateIdFunc("aws_directoryservicedata_group.test", flex.ResourceIdSeparator, "directory_id", "sam_account_name"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
			{
				ResourceName:    "aws_directoryservicedata_group.test",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
			{
				ResourceName:                         "aws_directoryservicedata_group_member.test",
				ImportState:                          true,
				ImportStateKind:                      resource.ImportCommandWithID,
				ImportStateIdFunc:                    acctest.CrossRegionAttrsImportStateIdFunc("aws_directoryservicedata_group_member.test", flex.ResourceIdSeparator, "directory_id", names.AttrGroupName, "member_name"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
			{
				ResourceName:    "aws_directoryservicedata_group_member.test",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
			{
				ResourceName:                         "aws_directoryservicedata_group_members_exclusive.test",
				ImportState:                          true,
				ImportStateKind:                      resource.ImportCommandWithID,
				ImportStateIdFunc:                    acctest.CrossRegionAttrsImportStateIdFunc("aws_directoryservicedata_group_members_exclusive.test", flex.ResourceIdSeparator, "directory_id", names.AttrGroupName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
			{
				ResourceName:    "aws_directoryservicedata_group_members_exclusive.test",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
		},
	})
}

func testAccGroupMemberNames(t *testing.T) (string, string) {
	t.Helper()

	// sAMAccountName is limited to 20 characters for users (and kept the same for
	// groups, so either can be used as a member).
	randomName := func() string {
		return fmt.Sprintf(
			"%s%s",
			acctest.ResourcePrefix,
			acctest.RandStringFromCharSet(t, 20-len(acctest.ResourcePrefix), "abcdefghijklmnopqrstuvwxyz0123456789"),
		)
	}

	return randomName(), randomName()
}

func testAccCheckGroupMemberDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_directoryservicedata_group_member" {
				continue
			}

			_, err := tfdirectoryservicedata.FindGroupMemberByFourPartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes[names.AttrGroupName], rs.Primary.Attributes["member_name"], rs.Primary.Attributes["member_realm"])
			// The directory is usually destroyed in the same run, which surfaces as access denied.
			if retry.NotFound(err) || testAccDirectoryGone(err) {
				continue
			}
			if err != nil {
				return smarterr.NewError(err)
			}

			return smarterr.NewError(errors.New("not destroyed"))
		}

		return nil
	}
}

// testAccCheckGroupMemberNotFound checks that memberName is not a direct member
// of the group of the named membership resource.
func testAccCheckGroupMemberNotFound(ctx context.Context, t *testing.T, name, memberName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		_, err := tfdirectoryservicedata.FindGroupMemberByFourPartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes[names.AttrGroupName], memberName, "")

		if retry.NotFound(err) {
			return nil
		}
		if err != nil {
			return smarterr.NewError(err)
		}

		return smarterr.NewError(fmt.Errorf("%s is reported as a direct member of %s; ListGroupMembers may return nested members", memberName, rs.Primary.Attributes[names.AttrGroupName]))
	}
}

func testAccCheckGroupMemberExists(ctx context.Context, t *testing.T, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		_, err := tfdirectoryservicedata.FindGroupMemberByFourPartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes[names.AttrGroupName], rs.Primary.Attributes["member_name"], rs.Primary.Attributes["member_realm"])

		if err != nil {
			return smarterr.NewError(err)
		}
		return nil
	}
}

func testAccGroupMemberConfig_groupAndUser(rName, domainName, groupName, userName string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
}

resource "aws_directoryservicedata_user" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[2]q
}
`, groupName, userName),
	)
}

func testAccGroupMemberConfig_basic(rName, domainName, groupName, userName string) string {
	return acctest.ConfigCompose(
		testAccGroupMemberConfig_groupAndUser(rName, domainName, groupName, userName),
		`
resource "aws_directoryservicedata_group_member" "test" {
  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.test.sam_account_name
  member_name  = aws_directoryservicedata_user.test.sam_account_name
}
`,
	)
}

func testAccGroupMemberConfig_duplicate(rName, domainName, groupName, userName string) string {
	return acctest.ConfigCompose(
		testAccGroupMemberConfig_basic(rName, domainName, groupName, userName),
		`
resource "aws_directoryservicedata_group_member" "duplicate" {
  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.test.sam_account_name
  member_name  = aws_directoryservicedata_user.test.sam_account_name
}
`,
	)
}

func testAccGroupMemberConfig_memberRealm(rName, domainName, groupName, userName, memberName, memberRealm string) string {
	return acctest.ConfigCompose(
		testAccGroupMemberConfig_groupAndUser(rName, domainName, groupName, userName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group_member" "test" {
  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.test.sam_account_name
  member_name  = %[1]q
  member_realm = %[2]q

  depends_on = [aws_directoryservicedata_user.test]
}
`, memberName, memberRealm),
	)
}

func testAccGroupMemberConfig_nestedGroup(rName, domainName, parentName, childName, userName string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "parent" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
}

resource "aws_directoryservicedata_group" "child" {
  directory_id     = local.directory_id
  sam_account_name = %[2]q
}

resource "aws_directoryservicedata_group_member" "test" {
  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.parent.sam_account_name
  member_name  = aws_directoryservicedata_group.child.sam_account_name
}

resource "aws_directoryservicedata_user" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[3]q
}

resource "aws_directoryservicedata_group_member" "child" {
  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.child.sam_account_name
  member_name  = aws_directoryservicedata_user.test.sam_account_name
}
`, parentName, childName, userName),
	)
}

// testAccCheckGroupMemberCount checks the number of direct members that the API
// returns over all pages.
func testAccCheckGroupMemberCount(ctx context.Context, t *testing.T, name string, want int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		members, err := tfdirectoryservicedata.FindGroupMembersByThreePartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes["sam_account_name"], "")
		if err != nil {
			return smarterr.NewError(err)
		}
		if got := len(members); got != want {
			return smarterr.NewError(fmt.Errorf("group has %d members, want %d", got, want))
		}

		return nil
	}
}

func testAccCreateComputer(ctx context.Context, t *testing.T, directoryID, computerName string) {
	t.Helper()

	conn := acctest.ProviderMeta(ctx, t).DSClient(ctx)
	_, err := conn.CreateComputer(ctx, &directoryservice.CreateComputerInput{
		ComputerName: aws.String(computerName),
		DirectoryId:  aws.String(directoryID),
		Password:     aws.String("Example-Not-Secret-1"),
	})
	if err != nil {
		t.Fatalf("creating computer: %s", err)
	}
}

// testAccGroupMemberConfig_names adds member to group by name. Neither has to be
// one of the objects that the configuration creates: a user, a group, and a second
// group named after the user.
func testAccGroupMemberConfig_names(rName, domainName, groupName, userName, group, member string) string {
	return acctest.ConfigCompose(
		testAccGroupMemberConfig_groupAndUser(rName, domainName, groupName, userName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "other" {
  directory_id     = local.directory_id
  sam_account_name = "g%[1]s"
}

resource "aws_directoryservicedata_group_member" "test" {
  directory_id = local.directory_id
  group_name   = %[2]q
  member_name  = %[3]q

  timeouts {
    create = "30s"
  }

  depends_on = [
    aws_directoryservicedata_group.other,
    aws_directoryservicedata_group.test,
    aws_directoryservicedata_user.test,
  ]
}
`, userName[1:], group, member),
	)
}

func testAccGroupMemberConfig_many(rName, domainName, groupName, userName string, count int) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
}

resource "aws_directoryservicedata_user" "test" {
  count = %[3]d

  directory_id     = local.directory_id
  sam_account_name = "%[2]s${count.index}"
}

resource "aws_directoryservicedata_group_member" "test" {
  count = %[3]d

  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.test.sam_account_name
  member_name  = aws_directoryservicedata_user.test[count.index].sam_account_name
}
`, groupName, userName[:18], count),
	)
}

func testAccGroupMemberConfig_invalidNesting(rName, domainName, parentName, childName string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "parent" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
  group_scope      = "Global"
}

resource "aws_directoryservicedata_group" "child" {
  directory_id     = local.directory_id
  sam_account_name = %[2]q
  group_scope      = "DomainLocal"
}

resource "aws_directoryservicedata_group_member" "test" {
  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.parent.sam_account_name
  member_name  = aws_directoryservicedata_group.child.sam_account_name
}
`, parentName, childName),
	)
}

func testAccGroupMemberConfig_computer(rName, domainName, groupName, computerName string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
}

resource "aws_directoryservicedata_group_member" "test" {
  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.test.sam_account_name
  member_name  = "%[2]s$"
}
`, groupName, computerName),
	)
}

func testAccGroupMemberConfig_regionOverride(rName, domainName, groupName, userName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigRegionalProvider(acctest.AlternateRegion()),
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "test" {
  region = %[3]q

  directory_id     = local.directory_id
  sam_account_name = %[1]q
}

resource "aws_directoryservicedata_user" "test" {
  region = %[3]q

  directory_id     = local.directory_id
  sam_account_name = %[2]q
}

resource "aws_directoryservicedata_group_member" "test" {
  region = %[3]q

  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.test.sam_account_name
  member_name  = aws_directoryservicedata_user.test.sam_account_name
}

resource "aws_directoryservicedata_group_members_exclusive" "test" {
  region = %[3]q

  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.test.sam_account_name
  member_names = [aws_directoryservicedata_group_member.test.member_name]
}
`, groupName, userName, acctest.Region()),
	)
}
