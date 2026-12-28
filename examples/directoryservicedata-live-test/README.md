# Directory Service Data live test

Runs the acceptance tests for directory users, groups, memberships and passwords against **one** AWS Managed Microsoft AD, instead of the usual directory per test. A directory takes 20 to 45 minutes to create and is billed by the hour, so sharing one keeps the cost and time down. In the run on December 28, 2026, the directory took 31 minutes to create and the 50 tests took 5 minutes.

> [!WARNING]
> This creates a paid directory. It is billed until you run `destroy`.
>
> Don't use `make sweep` to clean up. The directory sweeper deletes **every** directory in the region, and the user and group sweepers delete every user and group in every directory, not only those from the tests.

## Before you start

You need Go, Terraform 1.12 or later, Python 3, and the AWS CLI with credentials that can manage Directory Service, Directory Service Data and VPCs. The checks also read Cost Explorer. The script refuses to run as any role with `mountain-terraform` in its name.

If your credentials last an hour, start `apply` with fresh ones, and get new ones before `test`.

## Steps

Run these from this directory:

| Step | Command | What it does |
| --- | --- | --- |
| 1 | `./live-test.sh build` | Compiles the tests. Do this first, because it's slow and the directory shouldn't wait for it. |
| 2 | `./live-test.sh preflight` | Shows the identity, existing directories, limits, and earlier Directory Service usage. Changes nothing. |
| 3 | `./live-test.sh plan` | Saves a plan to review. It should add 5 resources. |
| 4 | `./live-test.sh apply` | Applies exactly that plan. Billing starts. |
| 5 | `./live-test.sh test` | Runs the tests and writes logs to `.work/`. |
| 6 | `./live-test.sh destroy` | Deletes everything without asking, then lists any directories and test VPCs that are left. |
| 7 | `./live-test.sh verify` | Lists them again. |

To run some of the tests again, pass a pattern: `./live-test.sh test 'TestAccDirectoryServiceDataUser_rename$'`. After changing the code, run `build` again. The directory can stay up meanwhile.

`TF_VAR_region` changes the region, which defaults to `us-east-1`. `PARALLEL` changes how many tests run at once, which defaults to 4 because a Standard directory allows 4 writes per second.

## What it doesn't cover

- The generated `_Identity_` and `_List_` tests, which each create their own directory. `_regionOverride` and `_sharedDirectory_list` cover the same behavior here.
- Members from a trusted domain, which need a second directory.
- The computer account that `TestAccDirectoryServiceDataGroupMember_computer` creates. AWS has no API to delete it, so it stays until the directory is destroyed.

## Using a directory that already exists

The tests share a directory whenever these are set. They create and delete their own users and groups in it, so never point them at a directory in use:

- `TF_ACC_DIRECTORY_SERVICE_DIRECTORY_ID`: the directory's ID
- `TF_ACC_DIRECTORY_SERVICE_DOMAIN_NAME`: its domain name
