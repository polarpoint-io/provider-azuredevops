package config

import (
	"encoding/json"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/crossplane/upjet/v2/pkg/registry"
)

// exampleFixes corrects example manifests scraped from the Terraform
// provider's docs where the docs disagree with the provider schema. Each fix
// edits the first example, which is the one written to examples-generated.
var exampleFixes = map[string]func(ex *registry.ResourceExample, m map[string]any){
	// The docs call the type argument service_endpoint_type; the schema calls
	// it type. authorization_parameters is a sensitive map, which Upjet turns
	// into a reference to a whole Secret, but the example generator adds a key
	// that the CRD rejects. It is optional, so leave it out of the generated
	// example; examples/cluster/serviceendpoint/genericv2.yaml shows how to
	// pass it with a Secret.
	"azuredevops_serviceendpoint_generic_v2": func(_ *registry.ResourceExample, m map[string]any) {
		if v, ok := m["service_endpoint_type"]; ok {
			m["type"] = v
			delete(m, "service_endpoint_type")
		}
		delete(m, "authorization_parameters")
	},
	// feed_url is required but missing from the docs example.
	"azuredevops_serviceendpoint_nuget": func(_ *registry.ResourceExample, m map[string]any) {
		m["feed_url"] = "https://api.nuget.org/v3/index.json"
	},
	// The docs read the project through a data source; point at the managed
	// Project in the same example instead so the selector resolves.
	"azuredevops_workitem": func(ex *registry.ResourceExample, m map[string]any) {
		m[fieldProjectID] = "${azuredevops_project.example.id}"
		ex.References[fieldProjectID] = "azuredevops_project.example.id"
	},
	// The docs example uses Git repository actions; query permissions take
	// Read, Contribute, Delete and ManagePermissions.
	"azuredevops_workitemquery_permissions": func(_ *registry.ResourceExample, m map[string]any) {
		m["permissions"] = map[string]any{
			"Read":              "Allow",
			"Contribute":        "Deny",
			"Delete":            "Deny",
			"ManagePermissions": "NotSet",
		}
	},
}

// configureExamples applies exampleFixes to the scraped resource metadata.
func configureExamples(p *ujconfig.Provider) {
	for name, fix := range exampleFixes {
		p.AddResourceConfigurator(name, func(r *ujconfig.Resource) {
			if r.MetaResource == nil || len(r.MetaResource.Examples) == 0 {
				return
			}
			ex := &r.MetaResource.Examples[0]
			m := map[string]any{}
			if err := json.Unmarshal([]byte(ex.Manifest), &m); err != nil {
				panic(errorf(name, err))
			}
			if ex.References == nil {
				ex.References = map[string]string{}
			}
			fix(ex, m)
			b, err := json.MarshalIndent(m, "", "  ")
			if err != nil {
				panic(errorf(name, err))
			}
			ex.Manifest = string(b)
			// Replace, not merge into, the parsed manifest.
			var paved fieldpath.Paved
			if err := paved.UnmarshalJSON(b); err != nil {
				panic(errorf(name, err))
			}
			ex.Paved = paved
		})
	}
}

func errorf(name string, err error) string {
	return "cannot fix example manifest for " + name + ": " + err.Error()
}
