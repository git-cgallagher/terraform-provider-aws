// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryservicedata_test

import (
	"errors"
	"fmt"
	"os"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/directoryservicedata/types"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfquerycheck "github.com/hashicorp/terraform-provider-aws/internal/acctest/querycheck"
	tfqueryfilter "github.com/hashicorp/terraform-provider-aws/internal/acctest/queryfilter"
	tfstatecheck "github.com/hashicorp/terraform-provider-aws/internal/acctest/statecheck"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// Environment variables that name an existing AWS Managed Microsoft AD for the
// acceptance tests to share. A directory takes about half an hour to create, so
// sharing one makes it practical to run many user and group tests at once. The
// directory must be in the default Region and have Directory Service Data access
// enabled. Set both or neither.
const (
	envVarSharedDirectoryID     = "TF_ACC_DIRECTORY_SERVICE_DIRECTORY_ID"
	envVarSharedDirectoryDomain = "TF_ACC_DIRECTORY_SERVICE_DOMAIN_NAME"
)

// testAccDirectoryDomainName returns the domain name of the shared directory, or
// a random one for a directory that the test creates.
func testAccDirectoryDomainName(t *testing.T) string {
	t.Helper()

	if os.Getenv(envVarSharedDirectoryID) == "" {
		return acctest.RandomDomainName(t)
	}

	// Failing beats skipping here: a skipped test looks like a passing run.
	domainName := os.Getenv(envVarSharedDirectoryDomain)
	if domainName == "" {
		t.Fatalf("%s must be set together with %s", envVarSharedDirectoryDomain, envVarSharedDirectoryID)
	}

	return domainName
}

// testAccDirectoryConfig sets local.directory_id to the shared directory, or to
// a new AWS Managed Microsoft AD.
func testAccDirectoryConfig(rName, domainName string) string {
	if directoryID := os.Getenv(envVarSharedDirectoryID); directoryID != "" {
		return fmt.Sprintf(`
locals {
  directory_id = %[1]q
}
`, directoryID)
	}

	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 2),
		fmt.Sprintf(`
resource "aws_directory_service_directory" "test" {
  name                         = %[1]q
  password                     = "SuperSecretPassw0rd"
  type                         = "MicrosoftAD"
  edition                      = "Standard"
  enable_directory_data_access = true

  vpc_settings {
    vpc_id     = aws_vpc.test.id
    subnet_ids = aws_subnet.test[*].id
  }
}

locals {
  directory_id = aws_directory_service_directory.test.id
}
`, domainName),
	)
}

// testAccDirectoryGone reports whether err means that the directory was destroyed
// together with the objects in it, which the API reports as access denied. A
// shared directory outlives the test, so there the error is a real one.
func testAccDirectoryGone(err error) bool {
	_, ok := errors.AsType[*awstypes.AccessDeniedException](err)

	return ok && os.Getenv(envVarSharedDirectoryID) == ""
}

// The other list tests each create a directory. With a shared one, this covers
// both list resources, including the attributes that aren't returned by default.
func TestAccDirectoryServiceData_sharedDirectory_list(t *testing.T) {
	ctx := acctest.Context(t)
	directoryID := acctest.SkipIfEnvVarNotSet(t, envVarSharedDirectoryID)

	groupName, userName := testAccGroupMemberNames(t)
	groupResourceName, userResourceName := "aws_directoryservicedata_group.test", "aws_directoryservicedata_user.test"
	groupIdentity, userIdentity := tfstatecheck.Identity(), tfstatecheck.Identity()
	variables := config.Variables{
		"directory_id": config.StringVariable(directoryID),
		"group_name":   config.StringVariable(groupName),
		"user_name":    config.StringVariable(userName),
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckDirectoryService(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DirectoryServiceDataServiceID),
		CheckDestroy:             testAccCheckUserDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/shared_directory/list/"),
				ConfigVariables: variables,
				ConfigStateChecks: []statecheck.StateCheck{
					groupIdentity.GetIdentity(groupResourceName),
					userIdentity.GetIdentity(userResourceName),
				},
			},
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/shared_directory/list/"),
				ConfigVariables: variables,
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc(groupResourceName, groupIdentity.Checks()),
					querycheck.ExpectResourceKnownValues(groupResourceName, tfqueryfilter.ByResourceIdentityFunc(groupIdentity.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New("other_attributes"), knownvalue.MapExact(map[string]knownvalue.Check{
							names.AttrDescription: knownvalue.StringExact("Listed group"),
						})),
					}),
					tfquerycheck.ExpectIdentityFunc(userResourceName, userIdentity.Checks()),
					querycheck.ExpectResourceKnownValues(userResourceName, tfqueryfilter.ByResourceIdentityFunc(userIdentity.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New("other_attributes"), knownvalue.MapExact(map[string]knownvalue.Check{
							"department": knownvalue.StringExact("Listed department"),
						})),
					}),
				},
			},
		},
	})
}
