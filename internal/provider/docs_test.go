// Copyright (c) AO Studio
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// resourcePageSections is the fixed structure of every resource page, in
// order. tfplugindocs would render a resource with no template of its own from
// the schema alone, so a new resource without one would publish a page with
// none of these sections.
var resourcePageSections = []string{
	"## At Apple",
	"## Lifecycle",
	"## Prerequisites",
	"## Example Usage",
	"{{ .SchemaMarkdown | trimspace }}",
	"## Import",
	"## Pitfalls",
}

// TestEveryResourceHasAStructuredPage fails on a registered resource whose
// template is missing, lacks a section, puts them out of order, or names no
// area for the Registry's sidebar.
func TestEveryResourceHasAStructuredPage(t *testing.T) {
	ctx := context.Background()
	subcategory := regexp.MustCompile(`(?m)^subcategory: "([^"]+)"$`)

	for _, newResource := range New("test")().Resources(ctx) {
		metadata := &resource.MetadataResponse{}
		newResource().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "apple"}, metadata)
		name := strings.TrimPrefix(metadata.TypeName, "apple_")
		path := filepath.Join("..", "..", "templates", "resources", name+".md.tmpl")

		content, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: no page template: %v", metadata.TypeName, err)
			continue
		}
		page := string(content)

		if !subcategory.MatchString(page) {
			t.Errorf("%s: the template names no subcategory", metadata.TypeName)
		}
		at := 0
		for _, section := range resourcePageSections {
			i := strings.Index(page[at:], section)
			if i < 0 {
				t.Errorf("%s: %q is missing, or out of order", metadata.TypeName, section)
				break
			}
			at += i + len(section)
		}
	}
}

// TestEveryDataSourceHasAnArea fails on a data source the shared template
// does not assign to an area, which would render as "UNASSIGNED".
func TestEveryDataSourceHasAnArea(t *testing.T) {
	ctx := context.Background()
	content, err := os.ReadFile(filepath.Join("..", "..", "templates", "data-sources.md.tmpl"))
	if err != nil {
		t.Fatal(err)
	}
	template := string(content)

	for _, newDataSource := range New("test")().DataSources(ctx) {
		metadata := &datasource.MetadataResponse{}
		newDataSource().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "apple"}, metadata)
		if !strings.Contains(template, `"`+metadata.TypeName+`"`) {
			t.Errorf("%s: templates/data-sources.md.tmpl assigns it no subcategory", metadata.TypeName)
		}
	}
}
