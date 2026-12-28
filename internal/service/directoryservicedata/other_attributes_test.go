// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package directoryservicedata

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/directoryservicedata/types"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
)

func TestOtherAttributeUpdates(t *testing.T) {
	t.Parallel()

	s := func(v string) awstypes.AttributeValue { return &awstypes.AttributeValueMemberS{Value: v} }
	ss := func(v ...string) awstypes.AttributeValue { return &awstypes.AttributeValueMemberSS{Value: v} }
	type attributes = map[string]awstypes.AttributeValue

	testCases := map[string]struct {
		current, want attributes
		managed       []string
		expected      map[awstypes.UpdateType]attributes
	}{
		"add": {
			want:     attributes{"title": s("Engineer")},
			managed:  []string{"title"},
			expected: map[awstypes.UpdateType]attributes{awstypes.UpdateTypeAdd: {"title": s("Engineer")}},
		},
		"replace a value set outside Terraform": {
			current:  attributes{"title": s("Manager")},
			want:     attributes{"title": s("Engineer")},
			managed:  []string{"title"},
			expected: map[awstypes.UpdateType]attributes{awstypes.UpdateTypeReplace: {"title": s("Engineer")}},
		},
		"remove sends the current value": {
			current:  attributes{"title": s("Manager")},
			managed:  []string{"title"},
			expected: map[awstypes.UpdateType]attributes{awstypes.UpdateTypeRemove: {"title": s("Manager")}},
		},
		"already removed": {
			managed:  []string{"title"},
			expected: map[awstypes.UpdateType]attributes{},
		},
		"unmanaged values are left alone": {
			current:  attributes{"company": s("Example"), "title": s("Engineer")},
			want:     attributes{"title": s("Engineer")},
			managed:  []string{"title"},
			expected: map[awstypes.UpdateType]attributes{},
		},
		"names ignore case": {
			current:  attributes{"wWWHomePage": s("https://example.com")},
			want:     attributes{"wwwhomepage": s("https://example.com")},
			managed:  []string{"wwwhomepage"},
			expected: map[awstypes.UpdateType]attributes{},
		},
		"sets ignore order": {
			current:  attributes{"servicePrincipalName": ss("HTTP/b", "HTTP/a")},
			want:     attributes{"servicePrincipalName": ss("HTTP/a", "HTTP/b")},
			managed:  []string{"servicePrincipalName"},
			expected: map[awstypes.UpdateType]attributes{},
		},
		"one update of each type": {
			current: attributes{"company": s("Old"), "pager": s("1")},
			want:    attributes{"company": s("New"), "title": s("Engineer")},
			managed: []string{"company", "pager", "title"},
			expected: map[awstypes.UpdateType]attributes{
				awstypes.UpdateTypeAdd:     {"title": s("Engineer")},
				awstypes.UpdateTypeRemove:  {"pager": s("1")},
				awstypes.UpdateTypeReplace: {"company": s("New")},
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := otherAttributeUpdates(testCase.current, testCase.want, testCase.managed); !reflect.DeepEqual(got, testCase.expected) {
				t.Errorf("got %v, want %v", got, testCase.expected)
			}
		})
	}
}

func TestRefreshOtherAttributes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	directory := map[string]awstypes.AttributeValue{
		"Department": &awstypes.AttributeValueMemberS{Value: "Engineering"},
		"Title":      &awstypes.AttributeValueMemberS{Value: "Engineer"},
	}
	null := fwtypes.NewMapValueOfNull[types.String](ctx)
	prior := fwtypes.NewMapValueOfMust[types.String](ctx, map[string]attr.Value{
		"DEPARTMENT": types.StringValue("Finance"),
		"pager":      types.StringValue("1"),
	})

	if got := refreshOtherAttributes(ctx, null, directory, userOtherAttributeNames, false); !got.IsNull() {
		t.Errorf("unmanaged attributes must stay null, got %s", got)
	}
	if got := refreshOtherAttributes(ctx, null, nil, userOtherAttributeNames, true); !got.IsNull() {
		t.Errorf("importing a user without attributes must give null, got %s", got)
	}
	if got, want := slices.Sorted(maps.Keys(refreshOtherAttributes(ctx, null, directory, userOtherAttributeNames, true).Elements())), []string{"department", "title"}; !slices.Equal(got, want) {
		t.Errorf("import: got %v, want %v", got, want)
	}

	// The configured spelling is kept, and an attribute without a value is dropped.
	want := fwtypes.NewMapValueOfMust[types.String](ctx, map[string]attr.Value{"DEPARTMENT": types.StringValue("Engineering")})
	if got := refreshOtherAttributes(ctx, prior, directory, userOtherAttributeNames, false); !got.Equal(want) {
		t.Errorf("refresh: got %s, want %s", got, want)
	}
}
