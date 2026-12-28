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

func TestAccDirectoryServiceDataUser_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := fmt.Sprintf(
		"%s%s",
		acctest.ResourcePrefix,
		acctest.RandStringFromCharSet(t, 20-len(acctest.ResourcePrefix), "abcdefghijklmnopqrstuvwxyz0123456789"),
	)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_basic(rName, domainName, samAccountName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName),
					resource.TestMatchResourceAttr(resourceName, "directory_id", regexache.MustCompile(`^d-[0-9a-f]{10}$`)),
					resource.TestCheckResourceAttr(resourceName, "sam_account_name", samAccountName),
					resource.TestCheckResourceAttrSet(resourceName, "distinguished_name"),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrEnabled),
					resource.TestCheckResourceAttrSet(resourceName, "realm"),
					resource.TestCheckResourceAttrSet(resourceName, "sid"),
					resource.TestCheckResourceAttrSet(resourceName, "user_principal_name"),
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

func TestAccDirectoryServiceDataUser_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := fmt.Sprintf(
		"%s%s",
		acctest.ResourcePrefix,
		acctest.RandStringFromCharSet(t, 20-len(acctest.ResourcePrefix), "abcdefghijklmnopqrstuvwxyz0123456789"),
	)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_basic(rName, domainName, samAccountName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfdirectoryservicedata.ResourceUser, resourceName),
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

func TestAccDirectoryServiceDataUser_update(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	emailAddress := acctest.RandomEmailAddress(domainName)
	updatedEmailAddress := acctest.RandomEmailAddress(domainName)
	samAccountName := fmt.Sprintf(
		"%s%s",
		acctest.ResourcePrefix,
		acctest.RandStringFromCharSet(t, 20-len(acctest.ResourcePrefix), "abcdefghijklmnopqrstuvwxyz0123456789"),
	)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_updated(rName, domainName, samAccountName, emailAddress, "John", "York"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "email_address", emailAddress),
					resource.TestCheckResourceAttr(resourceName, "given_name", "John"),
					resource.TestCheckResourceAttr(resourceName, "surname", "York"),
				),
			},
			{
				Config: testAccUserConfig_updated(rName, domainName, samAccountName, updatedEmailAddress, "John", "York"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "email_address", updatedEmailAddress),
					resource.TestCheckResourceAttr(resourceName, "given_name", "John"),
					resource.TestCheckResourceAttr(resourceName, "surname", "York"),
				),
			},
			{
				Config: testAccUserConfig_updated(rName, domainName, samAccountName, updatedEmailAddress, "Janet", "York"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(resourceName, "given_name", "Janet"),
			},
			{
				Config: testAccUserConfig_updated(rName, domainName, samAccountName, updatedEmailAddress, "Janet", "Newman"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr(resourceName, "surname", "Newman"),
			},
			{
				Config: testAccUserConfig_updated(rName, domainName, samAccountName, updatedEmailAddress, "James", "Smith"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "given_name", "James"),
					resource.TestCheckResourceAttr(resourceName, "surname", "Smith"),
				),
			},
			{
				Config: testAccUserConfig_basic(rName, domainName, samAccountName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "email_address"),
					resource.TestCheckNoResourceAttr(resourceName, "given_name"),
					resource.TestCheckNoResourceAttr(resourceName, "surname"),
				),
			},
			{
				Config: testAccUserConfig_updated(rName, domainName, samAccountName, updatedEmailAddress, "John", "York"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "email_address", updatedEmailAddress),
					resource.TestCheckResourceAttr(resourceName, "given_name", "John"),
					resource.TestCheckResourceAttr(resourceName, "surname", "York"),
				),
			},
		},
	})
}

// One update adds, replaces and removes attributes, which takes three API calls.
func TestAccDirectoryServiceDataUser_otherAttributes(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, `
  other_attributes = {
    department  = "Engineering"
    description = "First"
    title       = "Engineer"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "other_attributes.%", "3"),
					resource.TestCheckResourceAttr(resourceName, "other_attributes.department", "Engineering"),
					resource.TestCheckResourceAttr(resourceName, "other_attributes.title", "Engineer"),
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "department", "Engineering"),
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "title", "Engineer"),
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
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, `
  other_attributes = {
    department = "Finance"
    mobile     = "+1 555 0100"
    title      = "Engineer"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "department", "Finance"),
					testAccCheckUserOtherAttribute(ctx, t, resourceName, names.AttrDescription, ""),
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "mobile", "+1 555 0100"),
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "title", "Engineer"),
				),
			},
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, ``),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "other_attributes.%"),
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "department", ""),
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "mobile", ""),
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "title", ""),
				),
			},
		},
	})
}

// Sets every attribute that the provider accepts, to prove that the API accepts each
// one and returns it unchanged.
func TestAccDirectoryServiceDataUser_otherAttributes_all(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_allOtherAttributes(rName, domainName, samAccountName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "other_attributes.%", strconv.Itoa(len(tfdirectoryservicedata.UserOtherAttributeNames))),
					resource.TestCheckResourceAttrPair(resourceName, "other_attributes.manager", "aws_directoryservicedata_user.manager", "distinguished_name"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "directory_id", "sam_account_name"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "sam_account_name",
			},
		},
	})
}

// A value that the configuration does not manage plans nothing (step 1), and is taken
// over when the configuration sets it, although the API refuses to add an attribute
// that has a value (step 2). A change to a managed value is drift (step 2).
func TestAccDirectoryServiceDataUser_otherAttributes_outOfBand(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, ``),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserSetOtherAttribute(ctx, t, resourceName, "department", "Unmanaged", awstypes.UpdateTypeAdd),
				),
			},
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, `
  other_attributes = {
    department = "Managed"
  }
`),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "department", "Managed"),
					testAccCheckUserSetOtherAttribute(ctx, t, resourceName, "department", "Changed", awstypes.UpdateTypeReplace),
				),
			},
		},
	})
}

// The user is created before its other attributes are set. When that fails, the user
// must be in state, so that the next apply does not fail because it exists.
func TestAccDirectoryServiceDataUser_otherAttributes_invalidValue(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, `
  other_attributes = {
    manager = "CN=does-not-exist,OU=nowhere,DC=invalid"
  }
`),
				ExpectError: regexache.MustCompile(`UpdateUser`),
			},
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, `
  other_attributes = {
    title = "Engineer"
  }
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserOtherAttribute(ctx, t, resourceName, "title", "Engineer"),
				),
			},
		},
	})
}

func TestAccDirectoryServiceDataUser_servicePrincipalNames(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_servicePrincipalNames(rName, domainName, samAccountName, "HTTP", "MSSQLSvc"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "service_principal_names.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "service_principal_names.*", "HTTP/"+samAccountName),
					resource.TestCheckTypeSetElemAttr(resourceName, "service_principal_names.*", "MSSQLSvc/"+samAccountName),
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
				Config: testAccUserConfig_servicePrincipalNames(rName, domainName, samAccountName, "HTTP", "CIFS"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "service_principal_names.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "service_principal_names.*", "HTTP/"+samAccountName),
					resource.TestCheckTypeSetElemAttr(resourceName, "service_principal_names.*", "CIFS/"+samAccountName),
				),
			},
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, ``),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(resourceName, "service_principal_names.#"),
				),
			},
		},
	})
}

// Offboards a user, then brings the user back: only a password reset can enable one.
func TestAccDirectoryServiceDataUser_disable(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_11_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_password(rName, domainName, samAccountName, ``, 1),
			},
			{
				Config: testAccUserConfig_password(rName, domainName, samAccountName, `enabled = false`, 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtFalse),
				),
			},
			{
				Config: testAccUserConfig_password(rName, domainName, samAccountName, ``, 2),
			},
			{
				RefreshState: true,
				Check:        resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtTrue),
			},
		},
	})
}

func TestAccDirectoryServiceDataUser_rename(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName, newSAMAccountName := testAccSAMAccountName(t), testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, ``),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserExists(ctx, t, resourceName),
				),
			},
			{
				Config: testAccUserConfig_arguments(rName, domainName, newSAMAccountName, ``),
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

func TestAccDirectoryServiceDataUser_unicode(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName := testAccDirectoryDomainName(t)
	samAccountName := testAccSAMAccountName(t)
	resourceName := "aws_directoryservicedata_user.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, `
  given_name = "Zoë"
  surname    = "Müller-Łukasz"

  other_attributes = {
    displayName = "Müller-Łukasz, Zoë"
  }
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "given_name", "Zoë"),
					resource.TestCheckResourceAttr(resourceName, "surname", "Müller-Łukasz"),
					resource.TestCheckResourceAttr(resourceName, "other_attributes.displayName", "Müller-Łukasz, Zoë"),
				),
			},
		},
	})
}

// Creating a user that exists must fail rather than adopt it.
func TestAccDirectoryServiceDataUser_alreadyExists(t *testing.T) {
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
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccUserConfig_arguments(rName, domainName, samAccountName, ``),
			},
			{
				Config:      testAccUserConfig_duplicate(rName, domainName, samAccountName),
				ExpectError: regexache.MustCompile(`ConflictException`),
			},
		},
	})
}

// Each of these fails while planning, before anything reaches the directory.
func TestAccDirectoryServiceDataUser_invalidConfig(t *testing.T) {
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
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccUserConfig_arguments(rName, domainName, "name-longer-than-20-characters", ``),
				ExpectError: regexache.MustCompile(`(?s)string length must be between 1 and 20`),
			},
			{
				Config:      testAccUserConfig_arguments(rName, domainName, "has space", ``),
				ExpectError: regexache.MustCompile(`(?s)must contain only word characters`),
			},
			{
				Config:      testAccUserConfig_arguments(rName, domainName, samAccountName, `enabled = true`),
				ExpectError: regexache.MustCompile(`(?s)Value must be "false"`),
			},
			{
				Config:      testAccUserConfig_arguments(rName, domainName, samAccountName, `other_attributes = { objectGUID = "x" }`),
				ExpectError: regexache.MustCompile(`(?s)value must be one of`),
			},
			{
				Config:      testAccUserConfig_arguments(rName, domainName, samAccountName, `other_attributes = { mail = "x" }`),
				ExpectError: regexache.MustCompile(`(?s)value must be one of`),
			},
			{
				Config:      testAccUserConfig_arguments(rName, domainName, samAccountName, `other_attributes = { title = "" }`),
				ExpectError: regexache.MustCompile(`(?s)string length must be at least 1`),
			},
			{
				Config:      testAccUserConfig_arguments(rName, domainName, samAccountName, `other_attributes = { title = "a", Title = "b" }`),
				ExpectError: regexache.MustCompile(`(?s)Duplicate Attribute Name`),
			},
		},
	})
}

func TestAccDirectoryServiceDataUser_directoryNotFound(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	samAccountName := testAccSAMAccountName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccUserConfig_directoryNotFound(samAccountName),
				ExpectError: regexache.MustCompile(`(?i)(ResourceNotFound|AccessDenied)Exception`),
			},
		},
	})
}

func testAccCheckUserDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_directoryservicedata_user" {
				continue
			}

			_, err := tfdirectoryservicedata.FindUserByTwoPartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes["sam_account_name"])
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

func testAccCheckUserExists(ctx context.Context, t *testing.T, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		_, err := tfdirectoryservicedata.FindUserByTwoPartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes["sam_account_name"])

		if err != nil {
			return smarterr.NewError(err)
		}
		return nil
	}
}

func testAccUserConfig_basic(rName, domainName, samAccountName string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_user" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
}
`, samAccountName),
	)
}

func testAccUserConfig_updated(rName, domainName, samAccountName, emailAddress, givenName, surname string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_user" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
  email_address    = %[2]q
  given_name       = %[3]q
  surname          = %[4]q
}
		`, samAccountName, emailAddress, givenName, surname),
	)
}

// testAccSAMAccountName returns a random name of the 20 characters that a user's
// sAMAccountName is limited to.
func testAccSAMAccountName(t *testing.T) string {
	t.Helper()

	return fmt.Sprintf(
		"%s%s",
		acctest.ResourcePrefix,
		acctest.RandStringFromCharSet(t, 20-len(acctest.ResourcePrefix), "abcdefghijklmnopqrstuvwxyz0123456789"),
	)
}

// testAccCheckUserOtherAttribute reads an attribute from the API. An empty want
// means that the attribute has no value.
func testAccCheckUserOtherAttribute(ctx context.Context, t *testing.T, name, attribute, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		out, err := tfdirectoryservicedata.FindUserByTwoPartKey(ctx, conn, rs.Primary.Attributes["directory_id"], rs.Primary.Attributes["sam_account_name"], attribute)
		if err != nil {
			return smarterr.NewError(err)
		}

		var got string
		for k, v := range out.OtherAttributes {
			if v, ok := v.(*awstypes.AttributeValueMemberS); ok && strings.EqualFold(k, attribute) {
				got = v.Value
			}
		}
		if got != want {
			return smarterr.NewError(fmt.Errorf("%s is %q, want %q", attribute, got, want))
		}

		return nil
	}
}

// testAccCheckUserSetOtherAttribute sets an attribute through the API, outside Terraform.
func testAccCheckUserSetOtherAttribute(ctx context.Context, t *testing.T, name, attribute, value string, updateType awstypes.UpdateType) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return smarterr.NewError(errors.New("not found"))
		}

		conn := acctest.ProviderMeta(ctx, t).DirectoryServiceDataClient(ctx)
		_, err := conn.UpdateUser(ctx, &directoryservicedata.UpdateUserInput{
			DirectoryId:     aws.String(rs.Primary.Attributes["directory_id"]),
			OtherAttributes: map[string]awstypes.AttributeValue{attribute: &awstypes.AttributeValueMemberS{Value: value}},
			SAMAccountName:  aws.String(rs.Primary.Attributes["sam_account_name"]),
			UpdateType:      updateType,
		})

		return smarterr.NewError(err)
	}
}

// testAccUserConfig_arguments returns a user with extra arguments, as HCL.
func testAccUserConfig_arguments(rName, domainName, samAccountName, arguments string) string {
	return acctest.ConfigCompose(
		testAccDirectoryConfig(rName, domainName),
		fmt.Sprintf(`
resource "aws_directoryservicedata_user" "test" {
  directory_id     = local.directory_id
  sam_account_name = %[1]q
  %[2]s
}
`, samAccountName, arguments),
	)
}

func testAccUserConfig_duplicate(rName, domainName, samAccountName string) string {
	return acctest.ConfigCompose(
		testAccUserConfig_basic(rName, domainName, samAccountName),
		`
resource "aws_directoryservicedata_user" "duplicate" {
  directory_id     = local.directory_id
  sam_account_name = aws_directoryservicedata_user.test.sam_account_name
}
`,
	)
}

func testAccUserConfig_directoryNotFound(samAccountName string) string {
	return fmt.Sprintf(`
resource "aws_directoryservicedata_user" "test" {
  directory_id     = "d-0000000000"
  sam_account_name = %[1]q
}
`, samAccountName)
}

func testAccUserConfig_servicePrincipalNames(rName, domainName, samAccountName string, serviceClasses ...string) string {
	var names []string
	for _, v := range serviceClasses {
		names = append(names, strconv.Quote(v+"/"+samAccountName))
	}

	return testAccUserConfig_arguments(rName, domainName, samAccountName, fmt.Sprintf("service_principal_names = [%s]", strings.Join(names, ", ")))
}

func testAccUserConfig_password(rName, domainName, samAccountName, arguments string, version int) string {
	return acctest.ConfigCompose(
		testAccUserConfig_arguments(rName, domainName, samAccountName, arguments),
		fmt.Sprintf(`
resource "aws_directory_service_user_password" "test" {
  directory_id        = local.directory_id
  user_name           = aws_directoryservicedata_user.test.sam_account_name
  password_wo         = "Example-Not-Secret-%[1]d"
  password_wo_version = %[1]d
}
`, version),
	)
}

func testAccUserConfig_allOtherAttributes(rName, domainName, samAccountName string) string {
	return acctest.ConfigCompose(
		testAccUserConfig_arguments(rName, domainName, samAccountName, `
  other_attributes = {
    co                         = "United States"
    company                    = "Example Corp"
    department                 = "Engineering"
    description                = "Acceptance test user"
    displayName                = "Test User"
    facsimileTelephoneNumber   = "+1 555 0101"
    homePhone                  = "+1 555 0102"
    info                       = "Created by an acceptance test"
    initials                   = "TU"
    ipPhone                    = "0103"
    l                          = "Atlanta"
    manager                    = aws_directoryservicedata_user.manager.distinguished_name
    mobile                     = "+1 555 0104"
    pager                      = "+1 555 0105"
    physicalDeliveryOfficeName = "Suite 100"
    postalCode                 = "30301"
    preferredLanguage          = "en-US"
    st                         = "GA"
    streetAddress              = "1 Example Street"
    telephoneNumber            = "+1 555 0106"
    title                      = "Engineer"
    wWWHomePage                = "https://example.com"
  }
`),
		fmt.Sprintf(`
resource "aws_directoryservicedata_user" "manager" {
  directory_id     = local.directory_id
  sam_account_name = "m%[1]s"
}
`, samAccountName[1:]),
	)
}
