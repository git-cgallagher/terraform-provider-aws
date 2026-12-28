// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryservicedata

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	awstypes "github.com/aws/aws-sdk-go-v2/service/directoryservicedata/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const servicePrincipalNameAttribute = "servicePrincipalName"

// The single-valued attributes that Directory Service Data can write, by LDAP
// display name. Attributes with their own argument aren't repeated here.
// https://docs.aws.amazon.com/directoryservice/latest/admin-guide/ad_data_attributes.html.
var (
	userOtherAttributeNames = []string{
		"co",
		"company",
		"department",
		names.AttrDescription,
		"displayName",
		"facsimileTelephoneNumber",
		"homePhone",
		"info",
		"initials",
		"ipPhone",
		"l",
		"manager",
		"mobile",
		"pager",
		"physicalDeliveryOfficeName",
		"postalCode",
		"preferredLanguage",
		"st",
		"streetAddress",
		"telephoneNumber",
		"title",
		"wWWHomePage",
	}
	// AWS documents facsimileTelephoneNumber for groups too, but rejects any request
	// that names it, reads included.
	groupOtherAttributeNames = []string{
		names.AttrDescription,
		"displayName",
		"info",
		"mail",
		"wWWHomePage",
	}
)

func otherAttributesValidators(names []string) []validator.Map {
	return []validator.Map{
		mapvalidator.NoNullValues(),
		mapvalidator.KeysAre(stringvalidator.OneOfCaseInsensitive(names...)),
		mapvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
		uniqueKeysIgnoringCaseValidator{},
	}
}

// uniqueKeysIgnoringCaseValidator rejects keys that differ only by letter case,
// which name the same directory attribute.
type uniqueKeysIgnoringCaseValidator struct{}

func (uniqueKeysIgnoringCaseValidator) Description(context.Context) string {
	return "keys must be unique without regard to letter case"
}

func (v uniqueKeysIgnoringCaseValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v uniqueKeysIgnoringCaseValidator) ValidateMap(ctx context.Context, req validator.MapRequest, resp *validator.MapResponse) {
	seen := make(map[string]string)
	for _, key := range slices.Sorted(maps.Keys(req.ConfigValue.Elements())) {
		if other, ok := seen[strings.ToLower(key)]; ok {
			resp.Diagnostics.AddAttributeError(req.Path, "Duplicate Attribute Name", fmt.Sprintf("%q and %q name the same attribute: %s.", other, key, v.Description(ctx)))
			return
		}
		seen[strings.ToLower(key)] = key
	}
}

// findOtherAttribute looks an attribute up by name, ignoring case as the API does.
func findOtherAttribute(attributes map[string]awstypes.AttributeValue, name string) awstypes.AttributeValue {
	for k, v := range attributes {
		if strings.EqualFold(k, name) {
			return v
		}
	}

	return nil
}

// flattenOtherAttributes returns the values of the named attributes, keyed as
// named. Attributes without a value are left out.
func flattenOtherAttributes(attributes map[string]awstypes.AttributeValue, names []string) map[string]string {
	values := make(map[string]string)
	for _, name := range names {
		switch v := findOtherAttribute(attributes, name).(type) {
		case *awstypes.AttributeValueMemberS:
			values[name] = v.Value
		case *awstypes.AttributeValueMemberSS:
			if len(v.Value) == 1 {
				values[name] = v.Value[0]
			}
		}
	}

	return values
}

func flattenServicePrincipalNames(attributes map[string]awstypes.AttributeValue) []string {
	switch v := findOtherAttribute(attributes, servicePrincipalNameAttribute).(type) {
	case *awstypes.AttributeValueMemberS:
		return []string{v.Value}
	case *awstypes.AttributeValueMemberSS:
		return v.Value
	}

	return nil
}

func expandOtherAttributes(attributes fwtypes.MapOfString) map[string]string {
	values := make(map[string]string)
	for k, v := range attributes.Elements() {
		if v, ok := v.(types.String); ok {
			values[k] = v.ValueString()
		}
	}

	return values
}

// refreshOtherAttributes returns the directory's values for the attributes in
// prior. Attributes that the configuration doesn't manage are ignored, unless
// all is set, which returns every supported attribute that has a value.
func refreshOtherAttributes(ctx context.Context, prior fwtypes.MapOfString, attributes map[string]awstypes.AttributeValue, supported []string, all bool) fwtypes.MapOfString {
	names := supported
	if !all {
		if prior.IsNull() {
			return prior
		}
		names = slices.Collect(maps.Keys(prior.Elements()))
	}

	values := flattenOtherAttributes(attributes, names)
	if all && len(values) == 0 {
		return fwtypes.NewMapValueOfNull[types.String](ctx)
	}

	elements := make(map[string]attr.Value, len(values))
	for k, v := range values {
		elements[k] = types.StringValue(v)
	}

	return fwtypes.NewMapValueOfMust[types.String](ctx, elements)
}

// otherAttributeUpdates returns the attributes to send for each update type to
// get from the current values to the wanted ones. The API refuses to add an
// attribute that has a value or to replace one that doesn't, so the type depends
// on what the directory holds, which can differ from the prior state.
//
// managed lists every attribute to reconcile: one that is not in want is removed.
func otherAttributeUpdates(current map[string]awstypes.AttributeValue, want map[string]awstypes.AttributeValue, managed []string) map[awstypes.UpdateType]map[string]awstypes.AttributeValue {
	updates := make(map[awstypes.UpdateType]map[string]awstypes.AttributeValue)
	set := func(updateType awstypes.UpdateType, name string, value awstypes.AttributeValue) {
		if updates[updateType] == nil {
			updates[updateType] = make(map[string]awstypes.AttributeValue)
		}
		updates[updateType][name] = value
	}

	for _, name := range managed {
		currentValue, wantValue := findOtherAttribute(current, name), findOtherAttribute(want, name)

		switch {
		case wantValue == nil && currentValue == nil, equalAttributeValues(currentValue, wantValue):
		case wantValue == nil:
			set(awstypes.UpdateTypeRemove, name, currentValue)
		case currentValue == nil:
			set(awstypes.UpdateTypeAdd, name, wantValue)
		default:
			set(awstypes.UpdateTypeReplace, name, wantValue)
		}
	}

	return updates
}

func equalAttributeValues(a, b awstypes.AttributeValue) bool {
	av, aok := attributeValueStrings(a)
	bv, bok := attributeValueStrings(b)

	return aok && bok && slices.Equal(av, bv)
}

func attributeValueStrings(v awstypes.AttributeValue) ([]string, bool) {
	switch v := v.(type) {
	case *awstypes.AttributeValueMemberS:
		return []string{v.Value}, true
	case *awstypes.AttributeValueMemberSS:
		return slices.Sorted(slices.Values(v.Value)), true
	}

	return nil, false
}

func stringAttributeValues(values map[string]string) map[string]awstypes.AttributeValue {
	attributes := make(map[string]awstypes.AttributeValue, len(values))
	for k, v := range values {
		attributes[k] = &awstypes.AttributeValueMemberS{Value: v}
	}

	return attributes
}

// uniqueAttributeNames merges lists of attribute names, ignoring case.
func uniqueAttributeNames(lists ...[]string) []string {
	var names []string
	for _, name := range slices.Concat(lists...) {
		if !slices.ContainsFunc(names, func(v string) bool { return strings.EqualFold(v, name) }) {
			names = append(names, name)
		}
	}

	return names
}
