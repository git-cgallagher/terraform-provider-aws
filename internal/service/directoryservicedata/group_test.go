// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryservicedata_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/YakDriver/smarterr"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfdirectoryservicedata "github.com/hashicorp/terraform-provider-aws/internal/service/directoryservicedata"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccDirectoryServiceDataGroup_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := fmt.Sprintf(
		"%s%s",
		acctest.ResourcePrefix,
		acctest.RandStringFromCharSet(t, 64-len(acctest.ResourcePrefix), "abcdefghijklmnopqrstuvwxyz0123456789"),
	)
	resourceName := "aws_directoryservicedata_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupConfig_basic(rName, domainName, samAccountName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupExists(ctx, t, resourceName),
					resource.TestMatchResourceAttr(resourceName, "directory_id", regexache.MustCompile(`^d-[0-9a-f]{10}$`)),
					resource.TestCheckResourceAttr(resourceName, "sam_account_name", samAccountName),
					resource.TestCheckResourceAttrSet(resourceName, "distinguished_name"),
					resource.TestCheckResourceAttrSet(resourceName, "group_scope"),
					resource.TestCheckResourceAttrSet(resourceName, "group_type"),
					resource.TestCheckResourceAttrSet(resourceName, "sid"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "directory_id", "sam_account_name"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
			},
		},
	})
}

func TestAccDirectoryServiceDataGroup_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := fmt.Sprintf(
		"%s%s",
		acctest.ResourcePrefix,
		acctest.RandStringFromCharSet(t, 64-len(acctest.ResourcePrefix), "abcdefghijklmnopqrstuvwxyz0123456789"),
	)
	resourceName := "aws_directoryservicedata_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupConfig_basic(rName, domainName, samAccountName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfdirectoryservicedata.ResourceGroup, resourceName),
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

func TestAccDirectoryServiceDataGroup_update(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := fmt.Sprintf(
		"%s%s",
		acctest.ResourcePrefix,
		acctest.RandStringFromCharSet(t, 64-len(acctest.ResourcePrefix), "abcdefghijklmnopqrstuvwxyz0123456789"),
	)
	resourceName := "aws_directoryservicedata_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupConfig_updated(rName, domainName, samAccountName, "Global", "Security"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "group_scope", "Global"),
					resource.TestCheckResourceAttr(resourceName, "group_type", "Security"),
				),
			},
			{
				Config: testAccGroupConfig_updated(rName, domainName, samAccountName, "Universal", "Security"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "group_scope", "Universal"),
					resource.TestCheckResourceAttr(resourceName, "group_type", "Security"),
				),
			},
			{
				Config: testAccGroupConfig_updated(rName, domainName, samAccountName, "Universal", "Distribution"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "group_scope", "Universal"),
					resource.TestCheckResourceAttr(resourceName, "group_type", "Distribution"),
				),
			},
			{
				Config: testAccGroupConfig_updated(rName, domainName, samAccountName, "DomainLocal", "Security"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "group_scope", "DomainLocal"),
					resource.TestCheckResourceAttr(resourceName, "group_type", "Security"),
				),
			},
			{
				Config: testAccGroupConfig_updated(rName, domainName, samAccountName, "Universal", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "group_scope", "Universal"),
					resource.TestCheckResourceAttr(resourceName, "group_type", "Security"),
				),
			},
			{
				Config: testAccGroupConfig_updated(rName, domainName, samAccountName, "", "Distribution"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "group_scope", "Universal"),
					resource.TestCheckResourceAttr(resourceName, "group_type", "Distribution"),
				),
			},
		},
	})
}

// Sets every attribute that the provider accepts for a group, then changes and removes them.
func TestAccDirectoryServiceDataGroup_otherAttributes(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupConfig_arguments(rName, domainName, samAccountName, `
  other_attributes = {
    description              = "Acceptance test group"
    displayName              = "Test Group"
    facsimileTelephoneNumber = "+1 555 0101"
    info                     = "Created by an acceptance test"
    mail                     = "`+acctest.DefaultEmailAddress+`"
    wWWHomePage              = "https://example.com"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "other_attributes.%", strconv.Itoa(len(tfdirectoryservicedata.GroupOtherAttributeNames))),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "directory_id", "sam_account_name"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "directory_id",
			},
			{
				Config: testAccGroupConfig_arguments(rName, domainName, samAccountName, `
  other_attributes = {
    description = "Changed"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "other_attributes.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "other_attributes.description", "Changed"),
				),
			},
			{
				Config: testAccGroupConfig_arguments(rName, domainName, samAccountName, ``),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "other_attributes.%"),
				),
			},
		},
	})
}

func TestAccDirectoryServiceDataGroup_rename(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName, newSAMAccountName := testAccSAMAccountName(t), testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupConfig_arguments(rName, domainName, samAccountName, ``),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckGroupExists(ctx, t, resourceName),
				),
			},
			{
				Config: testAccGroupConfig_arguments(rName, domainName, newSAMAccountName, ``),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "sam_account_name", newSAMAccountName),
				),
			},
		},
	})
}

// Creating a group that exists must fail rather than adopt it.
func TestAccDirectoryServiceDataGroup_alreadyExists(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupConfig_arguments(rName, domainName, samAccountName, ``),
			},
			{
				Config:      testAccGroupConfig_duplicate(rName, domainName, samAccountName),
				ExpectError: regexache.MustCompile(`ConflictException`),
			},
		},
	})
}

// Active Directory changes Global to DomainLocal only by way of Universal. The failed
// update must leave the state as it was.
func TestAccDirectoryServiceDataGroup_invalidScopeChange(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccGroupConfig_arguments(rName, domainName, samAccountName, `group_scope = "Global"`),
			},
			{
				Config:      testAccGroupConfig_arguments(rName, domainName, samAccountName, `group_scope = "DomainLocal"`),
				ExpectError: regexache.MustCompile(`UpdateGroup`),
			},
			{
				Config: testAccGroupConfig_arguments(rName, domainName, samAccountName, `group_scope = "Global"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "group_scope", "Global"),
				),
			},
		},
	})
}

// Each of these fails while planning, before anything reaches the directory.
func TestAccDirectoryServiceDataGroup_invalidConfig(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccGroupConfig_arguments(rName, domainName, samAccountName, `group_scope = "Forest"`),
				ExpectError: regexache.MustCompile(`(?s)Invalid String Enum Value`),
			},
			{
				Config:      testAccGroupConfig_arguments(rName, domainName, samAccountName, `group_type = "Mail"`),
				ExpectError: regexache.MustCompile(`(?s)Invalid String Enum Value`),
			},
			{
				Config:      testAccGroupConfig_arguments(rName, domainName, samAccountName, `other_attributes = { department = "x" }`),
				ExpectError: regexache.MustCompile(`(?s)value must be one of`),
			},
			{
				Config:      testAccGroupConfig_arguments(rName, domainName, "a@b", ``),
				ExpectError: regexache.MustCompile(`(?s)must not contain any of`),
			},
		},
	})
}

func testAccCheckGroupDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_directoryservicedata_group" {
				continue
			}

			_, err := tfdirectoryservicedata.FindGroupByTwoPartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes["sam_account_name"])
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

func testAccCheckGroupExists(ctx context.Context, t *testing.T, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		_, err := tfdirectoryservicedata.FindGroupByTwoPartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes["sam_account_name"])

		if err != nil {
			return smarterr.NewError(err)
		}
		return nil
	}
}

func testAccGroupConfig_basic(rName, domainName, samAccountName string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
}
`, samAccountName),
	)
}

func testAccGroupConfig_updated(rName, domainName, samAccountName, groupScope, groupType string) string {
	groupScopeConfig, groupTypeConfig := "", ""
	if groupScope != "" {
		groupScopeConfig = fmt.Sprintf("group_scope = %q", groupScope)
	}
	if groupType != "" {
		groupTypeConfig = fmt.Sprintf("group_type = %q", groupType)
	}

	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
  %[2]s
  %[3]s
}
		`, samAccountName, groupScopeConfig, groupTypeConfig),
	)
}

// testAccGroupConfig_arguments returns a group with extra arguments, as HCL.
func testAccGroupConfig_arguments(rName, domainName, samAccountName, arguments string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_group" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
  %[2]s
}
`, samAccountName, arguments),
	)
}

func testAccGroupConfig_duplicate(rName, domainName, samAccountName string) string {
	return acctest.ConfigCompose(
		testAccGroupConfig_basic(rName, domainName, samAccountName),
		`
resource "aws_directoryservicedata_group" "duplicate" {
  directory_id     = local.directory_id
  sam_account_name = aws_directoryservicedata_group.test.sam_account_name
}
`,
	)
}
