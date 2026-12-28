#!/usr/bin/env bash
# Copyright IBM Corp. 2014, 2026
# SPDX-License-Identifier: MPL-2.0

# Runs the user and group acceptance tests against one directory. See README.md.

set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repo=$(cd "$here/../.." && pwd)
work="$here/.work"
region=${TF_VAR_region:-us-east-1}
parallel=${PARALLEL:-4}
mkdir -p "$work"

# Tests that create a directory of their own, and so are left out.
skip='_(Identity|List)_'

die() {
  echo "error: $*" >&2
  exit 1
}

check_identity() {
  local arn
  arn=$(aws sts get-caller-identity --query Arn --output text) || die "no AWS credentials"
  case $arn in
  *mountain-terraform*) die "refusing to run as $arn" ;;
  esac
  echo "running as $arn in $region"
}

list_directories() {
  aws ds describe-directories --region "$region" \
    --query 'DirectoryDescriptions[].[DirectoryId,Name,Stage]' --output text
}

tf() {
  terraform -chdir="$here" "$@"
}

build() {
  local pkg
  for pkg in directoryservicedata ds; do
    echo "compiling the $pkg tests"
    (cd "$repo" && go test -c -o "$work/$pkg.test" "./internal/service/$pkg")
  done
}

preflight() {
  check_identity
  [[ -x $work/ds.test && -x $work/directoryservicedata.test ]] || die "run 'build' first: compiling is slow, and the directory should not wait for it"
  echo "directories in $region now:"
  list_directories
  aws ds get-directory-limits --region "$region" \
    --query 'DirectoryLimits.[CloudOnlyMicrosoftADCurrentCount,CloudOnlyMicrosoftADLimit]' --output text
  echo "Directory Service cost in the last 12 months (any usage means that the free trial has started):"
  aws ce get-cost-and-usage --region us-east-1 --granularity MONTHLY --metrics UnblendedCost UsageQuantity \
    --time-period "Start=$(python3 -c 'import datetime as d; print((d.date.today().replace(day=1) - d.timedelta(days=334)).replace(day=1))'),End=$(date +%F)" \
    --filter '{"Dimensions":{"Key":"SERVICE","Values":["AWS Directory Service"]}}' \
    --query 'ResultsByTime[].[TimePeriod.Start,Total.UnblendedCost.Amount,Total.UsageQuantity.Amount]' --output text
}

plan() {
  check_identity
  tf init -input=false
  tf plan -input=false -out="$work/tfplan"
}

apply() {
  check_identity
  [[ -f $work/tfplan ]] || die "run 'plan' first, and have the plan approved"
  date -u +%FT%TZ >"$work/started"
  tf apply -input=false "$work/tfplan"
  rm "$work/tfplan"
}

run_tests() {
  local pattern=${1:-TestAcc} pkg failed=0 run log passes skips
  check_identity
  TF_ACC_DIRECTORY_SERVICE_DIRECTORY_ID=$(tf output -raw directory_id)
  TF_ACC_DIRECTORY_SERVICE_DOMAIN_NAME=$(tf output -raw domain_name)
  TF_ACC_TERRAFORM_PATH=$(command -v terraform)
  export TF_ACC=1 TF_ACC_DIRECTORY_SERVICE_DIRECTORY_ID TF_ACC_DIRECTORY_SERVICE_DOMAIN_NAME TF_ACC_TERRAFORM_PATH
  export AWS_DEFAULT_REGION=$region AWS_ALTERNATE_REGION=${ALTERNATE_REGION:-us-west-2}

  for pkg in directoryservicedata ds; do
    # The ds package also tests the directory itself, which is out of scope.
    run=$pattern
    [[ $pkg == ds && $pattern == TestAcc ]] && run='TestAccDSUserPassword_'

    log="$work/$pkg-$(date +%H%M%S).log"
    (cd "$repo/internal/service/$pkg" &&
      "$work/$pkg.test" -test.v -test.run "$run" -test.skip "$skip" -test.parallel "$parallel" -test.timeout 50m) >"$log" 2>&1 || failed=1

    passes=$(grep -c '^--- PASS' "$log" || true)
    skips=$(grep -c '^--- SKIP' "$log" || true)
    grep -E '^--- (FAIL|SKIP)|^panic' "$log" || true
    echo "$pkg: $passes passed, $skips skipped, log in $log"
    # A skipped acceptance test looks like a pass, so count it as a failure.
    [[ $skips == 0 ]] || failed=1
  done

  return "$failed"
}

destroy() {
  check_identity
  tf destroy -input=false -auto-approve
  verify
}

verify() {
  check_identity
  echo "directories left in $region:"
  list_directories
  echo "test VPCs left in $region:"
  aws ec2 describe-vpcs --region "$region" --filters Name=tag:Name,Values=tf-acc-shared-directory --query 'Vpcs[].VpcId' --output text
}

case ${1:-} in
build | preflight | plan | apply | destroy | verify) "$1" ;;
test) run_tests "${2:-}" ;;
*) die "usage: $0 build | preflight | plan | apply | test [pattern] | destroy | verify" ;;
esac
