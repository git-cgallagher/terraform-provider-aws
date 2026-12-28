// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryservicedata_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/directoryservicedata"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	tfdirectoryservicedata "github.com/hashicorp/terraform-provider-aws/internal/service/directoryservicedata"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccDirectoryServiceDataGroupMembersExclusive_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	otherName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_group_members_exclusive.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMembersExclusiveExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "member_names.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "member_names.*", userName),
					testAccCheckGroupMemberCount(ctx, t, "aws_directoryservicedata_group.test", 1),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "directory_id", names.AttrGroupName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
			{
				Config: testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, userName, otherName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "member_names.#", "2"),
					testAccCheckGroupMemberCount(ctx, t, "aws_directoryservicedata_group.test", 2),
				),
			},
			{
				Config: testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, otherName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "member_names.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "member_names.*", otherName),
					testAccCheckGroupMemberCount(ctx, t, "aws_directoryservicedata_group.test", 1),
				),
			},
			{
				Config: testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "member_names.#", "0"),
					testAccCheckGroupMemberCount(ctx, t, "aws_directoryservicedata_group.test", 0),
				),
			},
		},
	})
}

// A member added outside Terraform is drift, and the next apply removes it.
func TestAccDirectoryServiceDataGroupMembersExclusive_outOfBand(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	otherName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_group_members_exclusive.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config:             testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, userName),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberAdded(ctx, t, "aws_directoryservicedata_group.test", otherName),
				),
			},
			{
				Config: testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberCount(ctx, t, "aws_directoryservicedata_group.test", 1),
				),
			},
		},
	})
}

func TestAccDirectoryServiceDataGroupMembersExclusive_caseInsensitive(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	otherName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_group_members_exclusive.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, strings.ToUpper(userName)),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "member_names.#", "1"),
					testAccCheckGroupMemberCount(ctx, t, "aws_directoryservicedata_group.test", 1),
				),
			},
		},
	})
}

func TestAccDirectoryServiceDataGroupMembersExclusive_disappears_group(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	otherName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_group_members_exclusive.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config:             testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, userName),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMembersExclusiveExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfdirectoryservicedata.ResourceGroup, "aws_directoryservicedata_group.test"),
				),
			},
		},
	})
}

func TestAccDirectoryServiceDataGroupMembersExclusive_memberNotFound(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	groupName, userName := testAccGroupMemberNames(t)
	otherName := testAccSAMAccountName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config:      testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, userName, "tf-acc-no-such-user"),
				ExpectError: regexache.MustCompile(`adding tf-acc-no-such-user`),
			},
			{
				Config: testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName, userName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupMemberCount(ctx, t, "aws_directoryservicedata_group.test", 1),
				),
			},
		},
	})
}

func testAccCheckGroupMembersExclusiveExists(ctx context.Context, t *testing.T, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		members, err := tfdirectoryservicedata.FindGroupMembersByThreePartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes[names.AttrGroupName], rs.Primary.Attributes["member_realm"])
		if err != nil {
			return smarterr.NewError(err)
		}
		if got, want := strconv.Itoa(len(members)), rs.Primary.Attributes["member_names.#"]; got != want {
			return smarterr.NewError(fmt.Errorf("group has %s members, state has %s", got, want))
		}

		return nil
	}
}

// testAccCheckGroupMemberAdded adds a member to a group through the API, outside Terraform.
func testAccCheckGroupMemberAdded(ctx context.Context, t *testing.T, name, memberName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		_, err := conn.AddGroupMember(ctx, &directoryservicedata.AddGroupMemberInput{
			DirectoryId: aws.String(rs.Primary.Attributes["directory_id"]),
			GroupName:   aws.String(rs.Primary.Attributes["sam_account_name"]),
			MemberName:  aws.String(memberName),
		})

		return smarterr.NewError(err)
	}
}

func testAccGroupMembersExclusiveConfig_basic(rName, domainName, groupName, userName, otherName string, memberNames ...string) string {
	var quoted []string
	for _, v := range memberNames {
		quoted = append(quoted, strconv.Quote(v))
	}

	return acctest.ConfigCompose(
		testAccGroupMemberConfig_groupAndUser(rName, domainName, groupName, userName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_user" "other" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
}

resource "aws_directoryservicedata_group_members_exclusive" "test" {
  directory_id = local.directory_id
  group_name   = aws_directoryservicedata_group.test.sam_account_name
  member_names = [%[2]s]

  timeouts {
    create = "30s"
    update = "30s"
  }

  depends_on = [
    aws_directoryservicedata_user.other,
    aws_directoryservicedata_user.test,
  ]
}
`, otherName, strings.Join(quoted, ", ")),
	)
}
