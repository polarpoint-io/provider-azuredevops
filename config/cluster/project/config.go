package project

import (
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// Configure configures the project group.
func Configure(p *ujconfig.Provider) {
	p.AddResourceConfigurator("azuredevops_project", func(r *ujconfig.Resource) {
		r.ShortGroup = "project"
		r.Kind = "Project"
	})
}
