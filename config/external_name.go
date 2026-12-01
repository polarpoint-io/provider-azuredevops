package config

import (
	"github.com/crossplane/upjet/v2/pkg/config"
)

// ExternalNameConfigs contains all external name configurations for this
// provider. Only resources listed here are generated.
//
// Azure DevOps assigns IDs (GUIDs or numbers) to most objects, and the
// Terraform provider builds composite IDs for the rest, so every resource uses
// the Terraform resource ID as its external name. To import an existing
// object, set the crossplane.io/external-name annotation to the ID that the
// Terraform provider's import documentation gives for that resource.
var ExternalNameConfigs = map[string]config.ExternalName{
	"azuredevops_agent_pool":                                  config.IdentifierFromProvider,
	"azuredevops_agent_queue":                                 config.IdentifierFromProvider,
	"azuredevops_area":                                        config.IdentifierFromProvider,
	"azuredevops_area_permissions":                            config.IdentifierFromProvider,
	"azuredevops_branch_policy_auto_reviewers":                config.IdentifierFromProvider,
	"azuredevops_branch_policy_build_validation":              config.IdentifierFromProvider,
	"azuredevops_branch_policy_comment_resolution":            config.IdentifierFromProvider,
	"azuredevops_branch_policy_merge_types":                   config.IdentifierFromProvider,
	"azuredevops_branch_policy_min_reviewers":                 config.IdentifierFromProvider,
	"azuredevops_branch_policy_status_check":                  config.IdentifierFromProvider,
	"azuredevops_branch_policy_work_item_linking":             config.IdentifierFromProvider,
	tfBuildDefinition:                                         config.IdentifierFromProvider,
	"azuredevops_build_definition_permissions":                config.IdentifierFromProvider,
	"azuredevops_build_folder":                                config.IdentifierFromProvider,
	"azuredevops_build_folder_permissions":                    config.IdentifierFromProvider,
	"azuredevops_check_approval":                              config.IdentifierFromProvider,
	"azuredevops_check_branch_control":                        config.IdentifierFromProvider,
	"azuredevops_check_business_hours":                        config.IdentifierFromProvider,
	"azuredevops_check_exclusive_lock":                        config.IdentifierFromProvider,
	"azuredevops_check_required_template":                     config.IdentifierFromProvider,
	"azuredevops_check_rest_api":                              config.IdentifierFromProvider,
	"azuredevops_dashboard":                                   config.IdentifierFromProvider,
	"azuredevops_deployment_group":                            config.IdentifierFromProvider,
	"azuredevops_elastic_pool":                                config.IdentifierFromProvider,
	"azuredevops_environment":                                 config.IdentifierFromProvider,
	"azuredevops_environment_resource_kubernetes":             config.IdentifierFromProvider,
	"azuredevops_extension":                                   config.IdentifierFromProvider,
	tfFeed:                                                    config.IdentifierFromProvider,
	"azuredevops_feed_permission":                             config.IdentifierFromProvider,
	"azuredevops_feed_retention_policy":                       config.IdentifierFromProvider,
	"azuredevops_git_permissions":                             config.IdentifierFromProvider,
	tfGitRepository:                                           config.IdentifierFromProvider,
	"azuredevops_git_repository_branch":                       config.IdentifierFromProvider,
	"azuredevops_git_repository_file":                         config.IdentifierFromProvider,
	"azuredevops_group":                                       config.IdentifierFromProvider,
	"azuredevops_group_entitlement":                           config.IdentifierFromProvider,
	"azuredevops_group_membership":                            config.IdentifierFromProvider,
	"azuredevops_iteration_permissions":                       config.IdentifierFromProvider,
	"azuredevops_library_permissions":                         config.IdentifierFromProvider,
	"azuredevops_pipeline_authorization":                      config.IdentifierFromProvider,
	tfProject:                                                 config.IdentifierFromProvider,
	"azuredevops_project_features":                            config.IdentifierFromProvider,
	"azuredevops_project_permissions":                         config.IdentifierFromProvider,
	"azuredevops_project_pipeline_settings":                   config.IdentifierFromProvider,
	"azuredevops_project_tags":                                config.IdentifierFromProvider,
	"azuredevops_repository_policy_author_email_pattern":      config.IdentifierFromProvider,
	"azuredevops_repository_policy_case_enforcement":          config.IdentifierFromProvider,
	"azuredevops_repository_policy_check_credentials":         config.IdentifierFromProvider,
	"azuredevops_repository_policy_file_path_pattern":         config.IdentifierFromProvider,
	"azuredevops_repository_policy_max_file_size":             config.IdentifierFromProvider,
	"azuredevops_repository_policy_max_path_length":           config.IdentifierFromProvider,
	"azuredevops_repository_policy_reserved_names":            config.IdentifierFromProvider,
	"azuredevops_resource_authorization":                      config.IdentifierFromProvider,
	"azuredevops_security_permissions":                        config.IdentifierFromProvider,
	"azuredevops_securityrole_assignment":                     config.IdentifierFromProvider,
	"azuredevops_service_principal_entitlement":               config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_argocd":                      config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_artifactory":                 config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_aws":                         config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_azure_service_bus":           config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_azurecr":                     config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_azuredevops":                 config.IdentifierFromProvider,
	tfServiceendpointAzurerm:                                  config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_bitbucket":                   config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_black_duck":                  config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_checkmarx_one":               config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_checkmarx_sast":              config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_checkmarx_sca":               config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_dockerregistry":              config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_dynamics_lifecycle_services": config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_externaltfs":                 config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_gcp_terraform":               config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_generic":                     config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_generic_git":                 config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_generic_v2":                  config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_github":                      config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_github_enterprise":           config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_gitlab":                      config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_incomingwebhook":             config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_jenkins":                     config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_jfrog_artifactory_v2":        config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_jfrog_distribution_v2":       config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_jfrog_platform_v2":           config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_jfrog_xray_v2":               config.IdentifierFromProvider,
	tfServiceendpointKubernetes:                               config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_maven":                       config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_nexus":                       config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_npm":                         config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_nuget":                       config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_octopusdeploy":               config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_openshift":                   config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_permissions":                 config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_runpipeline":                 config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_servicefabric":               config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_snyk":                        config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_sonarcloud":                  config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_sonarqube":                   config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_ssh":                         config.IdentifierFromProvider,
	"azuredevops_serviceendpoint_visualstudiomarketplace":     config.IdentifierFromProvider,
	"azuredevops_servicehook_permissions":                     config.IdentifierFromProvider,
	"azuredevops_servicehook_storage_queue_pipelines":         config.IdentifierFromProvider,
	"azuredevops_servicehook_webhook_tfs":                     config.IdentifierFromProvider,
	"azuredevops_tagging_permissions":                         config.IdentifierFromProvider,
	tfTeam:                                                    config.IdentifierFromProvider,
	"azuredevops_team_administrators":                         config.IdentifierFromProvider,
	"azuredevops_team_members":                                config.IdentifierFromProvider,
	"azuredevops_user_entitlement":                            config.IdentifierFromProvider,
	tfVariableGroup:                                           config.IdentifierFromProvider,
	"azuredevops_variable_group_permissions":                  config.IdentifierFromProvider,
	"azuredevops_variable_group_variable":                     config.IdentifierFromProvider,
	"azuredevops_wiki":                                        config.IdentifierFromProvider,
	"azuredevops_wiki_page":                                   config.IdentifierFromProvider,
	"azuredevops_workitem":                                    config.IdentifierFromProvider,
	"azuredevops_workitemquery":                               config.IdentifierFromProvider,
	tfWorkitemqueryFolder:                                     config.IdentifierFromProvider,
	"azuredevops_workitemquery_permissions":                   config.IdentifierFromProvider,
	"azuredevops_workitemtracking_field":                      config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_control":             config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_field":               config.IdentifierFromProvider,
	tfWorkitemtrackingprocessGroup:                            config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_inherited_control":   config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_inherited_page":      config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_inherited_state":     config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_list":                config.IdentifierFromProvider,
	tfWorkitemtrackingprocessPage:                             config.IdentifierFromProvider,
	tfWorkitemtrackingprocessProcess:                          config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_process_permissions": config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_rule":                config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_state":               config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_system_control":      config.IdentifierFromProvider,
	"azuredevops_workitemtrackingprocess_workitemtype":        config.IdentifierFromProvider,
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
