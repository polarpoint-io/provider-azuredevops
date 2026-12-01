package config

import (
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// Terraform resource names that other resources reference.
const (
	tfBuildDefinition                = "azuredevops_build_definition"
	tfFeed                           = "azuredevops_feed"
	tfGitRepository                  = "azuredevops_git_repository"
	tfProject                        = "azuredevops_project"
	tfServiceendpointAzurerm         = "azuredevops_serviceendpoint_azurerm"
	tfServiceendpointKubernetes      = "azuredevops_serviceendpoint_kubernetes"
	tfTeam                           = "azuredevops_team"
	tfVariableGroup                  = "azuredevops_variable_group"
	tfWorkitemqueryFolder            = "azuredevops_workitemquery_folder"
	tfWorkitemtrackingprocessGroup   = "azuredevops_workitemtrackingprocess_group"
	tfWorkitemtrackingprocessPage    = "azuredevops_workitemtrackingprocess_page"
	tfWorkitemtrackingprocessProcess = "azuredevops_workitemtrackingprocess_process"
)

// API groups.
const (
	groupBuild           = "build"
	groupFeed            = "feed"
	groupGit             = "git"
	groupIdentity        = "identity"
	groupOrganization    = "organization"
	groupPipeline        = "pipeline"
	groupPolicy          = "policy"
	groupProcess         = "process"
	groupProject         = "project"
	groupServiceendpoint = "serviceendpoint"
	groupServicehook     = "servicehook"
	groupTeam            = "team"
	groupWiki            = "wiki"
	groupWorkitem        = "workitem"
)

// Terraform fields that hold references in many resources.
const (
	fieldProcessID                 = "process_id"
	fieldProjectID                 = "project_id"
	fieldRepositoryIDs             = "repository_ids"
	fieldSettingsScopeRepositoryID = "settings.scope.repository_id"
)

// groupKind is the Crossplane API short group and kind for a Terraform resource.
type groupKind struct {
	group string
	kind  string
}

// resourceGroupKinds maps every Terraform resource to its API group and kind.
// Keep it sorted by resource name.
var resourceGroupKinds = map[string]groupKind{
	"azuredevops_agent_pool":                                  {groupPipeline, "AgentPool"},
	"azuredevops_agent_queue":                                 {groupPipeline, "AgentQueue"},
	"azuredevops_area":                                        {groupProject, "Area"},
	"azuredevops_area_permissions":                            {groupProject, "AreaPermissions"},
	"azuredevops_branch_policy_auto_reviewers":                {groupPolicy, "BranchAutoReviewers"},
	"azuredevops_branch_policy_build_validation":              {groupPolicy, "BranchBuildValidation"},
	"azuredevops_branch_policy_comment_resolution":            {groupPolicy, "BranchCommentResolution"},
	"azuredevops_branch_policy_merge_types":                   {groupPolicy, "BranchMergeTypes"},
	"azuredevops_branch_policy_min_reviewers":                 {groupPolicy, "BranchMinReviewers"},
	"azuredevops_branch_policy_status_check":                  {groupPolicy, "BranchStatusCheck"},
	"azuredevops_branch_policy_work_item_linking":             {groupPolicy, "BranchWorkItemLinking"},
	tfBuildDefinition:                                         {groupBuild, "Definition"},
	"azuredevops_build_definition_permissions":                {groupBuild, "DefinitionPermissions"},
	"azuredevops_build_folder":                                {groupBuild, "Folder"},
	"azuredevops_build_folder_permissions":                    {groupBuild, "FolderPermissions"},
	"azuredevops_check_approval":                              {groupPipeline, "CheckApproval"},
	"azuredevops_check_branch_control":                        {groupPipeline, "CheckBranchControl"},
	"azuredevops_check_business_hours":                        {groupPipeline, "CheckBusinessHours"},
	"azuredevops_check_exclusive_lock":                        {groupPipeline, "CheckExclusiveLock"},
	"azuredevops_check_required_template":                     {groupPipeline, "CheckRequiredTemplate"},
	"azuredevops_check_rest_api":                              {groupPipeline, "CheckRESTAPI"},
	"azuredevops_dashboard":                                   {groupTeam, "Dashboard"},
	"azuredevops_deployment_group":                            {groupPipeline, "DeploymentGroup"},
	"azuredevops_elastic_pool":                                {groupPipeline, "ElasticPool"},
	"azuredevops_environment":                                 {groupPipeline, "Environment"},
	"azuredevops_environment_resource_kubernetes":             {groupPipeline, "EnvironmentResourceKubernetes"},
	"azuredevops_extension":                                   {groupOrganization, "Extension"},
	tfFeed:                                                    {groupFeed, "Feed"},
	"azuredevops_feed_permission":                             {groupFeed, "Permission"},
	"azuredevops_feed_retention_policy":                       {groupFeed, "RetentionPolicy"},
	"azuredevops_git_permissions":                             {groupGit, "Permissions"},
	tfGitRepository:                                           {groupGit, "Repository"},
	"azuredevops_git_repository_branch":                       {groupGit, "RepositoryBranch"},
	"azuredevops_git_repository_file":                         {groupGit, "RepositoryFile"},
	"azuredevops_group":                                       {groupIdentity, "Group"},
	"azuredevops_group_entitlement":                           {groupIdentity, "GroupEntitlement"},
	"azuredevops_group_membership":                            {groupIdentity, "GroupMembership"},
	"azuredevops_iteration_permissions":                       {groupProject, "IterationPermissions"},
	"azuredevops_library_permissions":                         {groupPipeline, "LibraryPermissions"},
	"azuredevops_pipeline_authorization":                      {groupPipeline, "PipelineAuthorization"},
	tfProject:                                                 {groupProject, "Project"},
	"azuredevops_project_features":                            {groupProject, "Features"},
	"azuredevops_project_permissions":                         {groupProject, "Permissions"},
	"azuredevops_project_pipeline_settings":                   {groupProject, "PipelineSettings"},
	"azuredevops_project_tags":                                {groupProject, "Tags"},
	"azuredevops_repository_policy_author_email_pattern":      {groupPolicy, "RepositoryAuthorEmailPattern"},
	"azuredevops_repository_policy_case_enforcement":          {groupPolicy, "RepositoryCaseEnforcement"},
	"azuredevops_repository_policy_check_credentials":         {groupPolicy, "RepositoryCheckCredentials"},
	"azuredevops_repository_policy_file_path_pattern":         {groupPolicy, "RepositoryFilePathPattern"},
	"azuredevops_repository_policy_max_file_size":             {groupPolicy, "RepositoryMaxFileSize"},
	"azuredevops_repository_policy_max_path_length":           {groupPolicy, "RepositoryMaxPathLength"},
	"azuredevops_repository_policy_reserved_names":            {groupPolicy, "RepositoryReservedNames"},
	"azuredevops_resource_authorization":                      {groupPipeline, "ResourceAuthorization"},
	"azuredevops_security_permissions":                        {groupIdentity, "SecurityPermissions"},
	"azuredevops_securityrole_assignment":                     {groupIdentity, "SecurityRoleAssignment"},
	"azuredevops_service_principal_entitlement":               {groupIdentity, "ServicePrincipalEntitlement"},
	"azuredevops_serviceendpoint_argocd":                      {groupServiceendpoint, "ArgoCD"},
	"azuredevops_serviceendpoint_artifactory":                 {groupServiceendpoint, "Artifactory"},
	"azuredevops_serviceendpoint_aws":                         {groupServiceendpoint, "AWS"},
	"azuredevops_serviceendpoint_azure_service_bus":           {groupServiceendpoint, "AzureServiceBus"},
	"azuredevops_serviceendpoint_azurecr":                     {groupServiceendpoint, "AzureCR"},
	"azuredevops_serviceendpoint_azuredevops":                 {groupServiceendpoint, "AzureDevOps"},
	tfServiceendpointAzurerm:                                  {groupServiceendpoint, "AzureRM"},
	"azuredevops_serviceendpoint_bitbucket":                   {groupServiceendpoint, "Bitbucket"},
	"azuredevops_serviceendpoint_black_duck":                  {groupServiceendpoint, "BlackDuck"},
	"azuredevops_serviceendpoint_checkmarx_one":               {groupServiceendpoint, "CheckmarxOne"},
	"azuredevops_serviceendpoint_checkmarx_sast":              {groupServiceendpoint, "CheckmarxSAST"},
	"azuredevops_serviceendpoint_checkmarx_sca":               {groupServiceendpoint, "CheckmarxSCA"},
	"azuredevops_serviceendpoint_dockerregistry":              {groupServiceendpoint, "DockerRegistry"},
	"azuredevops_serviceendpoint_dynamics_lifecycle_services": {groupServiceendpoint, "DynamicsLifecycleServices"},
	"azuredevops_serviceendpoint_externaltfs":                 {groupServiceendpoint, "ExternalTFS"},
	"azuredevops_serviceendpoint_gcp_terraform":               {groupServiceendpoint, "GCPTerraform"},
	"azuredevops_serviceendpoint_generic":                     {groupServiceendpoint, "Generic"},
	"azuredevops_serviceendpoint_generic_git":                 {groupServiceendpoint, "GenericGit"},
	"azuredevops_serviceendpoint_generic_v2":                  {groupServiceendpoint, "GenericV2"},
	"azuredevops_serviceendpoint_github":                      {groupServiceendpoint, "GitHub"},
	"azuredevops_serviceendpoint_github_enterprise":           {groupServiceendpoint, "GitHubEnterprise"},
	"azuredevops_serviceendpoint_gitlab":                      {groupServiceendpoint, "GitLab"},
	"azuredevops_serviceendpoint_incomingwebhook":             {groupServiceendpoint, "IncomingWebhook"},
	"azuredevops_serviceendpoint_jenkins":                     {groupServiceendpoint, "Jenkins"},
	"azuredevops_serviceendpoint_jfrog_artifactory_v2":        {groupServiceendpoint, "JFrogArtifactoryV2"},
	"azuredevops_serviceendpoint_jfrog_distribution_v2":       {groupServiceendpoint, "JFrogDistributionV2"},
	"azuredevops_serviceendpoint_jfrog_platform_v2":           {groupServiceendpoint, "JFrogPlatformV2"},
	"azuredevops_serviceendpoint_jfrog_xray_v2":               {groupServiceendpoint, "JFrogXrayV2"},
	tfServiceendpointKubernetes:                               {groupServiceendpoint, "Kubernetes"},
	"azuredevops_serviceendpoint_maven":                       {groupServiceendpoint, "Maven"},
	"azuredevops_serviceendpoint_nexus":                       {groupServiceendpoint, "Nexus"},
	"azuredevops_serviceendpoint_npm":                         {groupServiceendpoint, "NPM"},
	"azuredevops_serviceendpoint_nuget":                       {groupServiceendpoint, "NuGet"},
	"azuredevops_serviceendpoint_octopusdeploy":               {groupServiceendpoint, "OctopusDeploy"},
	"azuredevops_serviceendpoint_openshift":                   {groupServiceendpoint, "OpenShift"},
	"azuredevops_serviceendpoint_permissions":                 {groupServiceendpoint, "Permissions"},
	"azuredevops_serviceendpoint_runpipeline":                 {groupServiceendpoint, "RunPipeline"},
	"azuredevops_serviceendpoint_servicefabric":               {groupServiceendpoint, "ServiceFabric"},
	"azuredevops_serviceendpoint_snyk":                        {groupServiceendpoint, "Snyk"},
	"azuredevops_serviceendpoint_sonarcloud":                  {groupServiceendpoint, "SonarCloud"},
	"azuredevops_serviceendpoint_sonarqube":                   {groupServiceendpoint, "SonarQube"},
	"azuredevops_serviceendpoint_ssh":                         {groupServiceendpoint, "SSH"},
	"azuredevops_serviceendpoint_visualstudiomarketplace":     {groupServiceendpoint, "VisualStudioMarketplace"},
	"azuredevops_servicehook_permissions":                     {groupServicehook, "Permissions"},
	"azuredevops_servicehook_storage_queue_pipelines":         {groupServicehook, "StorageQueuePipelines"},
	"azuredevops_servicehook_webhook_tfs":                     {groupServicehook, "WebhookTFS"},
	"azuredevops_tagging_permissions":                         {groupProject, "TaggingPermissions"},
	tfTeam:                                                    {groupTeam, "Team"},
	"azuredevops_team_administrators":                         {groupTeam, "Administrators"},
	"azuredevops_team_members":                                {groupTeam, "Members"},
	"azuredevops_user_entitlement":                            {groupIdentity, "UserEntitlement"},
	tfVariableGroup:                                           {groupPipeline, "VariableGroup"},
	"azuredevops_variable_group_permissions":                  {groupPipeline, "VariableGroupPermissions"},
	"azuredevops_variable_group_variable":                     {groupPipeline, "VariableGroupVariable"},
	"azuredevops_wiki":                                        {groupWiki, "Wiki"},
	"azuredevops_wiki_page":                                   {groupWiki, "Page"},
	"azuredevops_workitem":                                    {groupWorkitem, "WorkItem"},
	"azuredevops_workitemquery":                               {groupWorkitem, "Query"},
	tfWorkitemqueryFolder:                                     {groupWorkitem, "QueryFolder"},
	"azuredevops_workitemquery_permissions":                   {groupWorkitem, "QueryPermissions"},
	"azuredevops_workitemtracking_field":                      {groupWorkitem, "Field"},
	"azuredevops_workitemtrackingprocess_control":             {groupProcess, "Control"},
	"azuredevops_workitemtrackingprocess_field":               {groupProcess, "Field"},
	tfWorkitemtrackingprocessGroup:                            {groupProcess, "Group"},
	"azuredevops_workitemtrackingprocess_inherited_control":   {groupProcess, "InheritedControl"},
	"azuredevops_workitemtrackingprocess_inherited_page":      {groupProcess, "InheritedPage"},
	"azuredevops_workitemtrackingprocess_inherited_state":     {groupProcess, "InheritedState"},
	"azuredevops_workitemtrackingprocess_list":                {groupProcess, "PickList"},
	tfWorkitemtrackingprocessPage:                             {groupProcess, "Page"},
	tfWorkitemtrackingprocessProcess:                          {groupProcess, "Process"},
	"azuredevops_workitemtrackingprocess_process_permissions": {groupProcess, "ProcessPermissions"},
	"azuredevops_workitemtrackingprocess_rule":                {groupProcess, "Rule"},
	"azuredevops_workitemtrackingprocess_state":               {groupProcess, "State"},
	"azuredevops_workitemtrackingprocess_system_control":      {groupProcess, "SystemControl"},
	"azuredevops_workitemtrackingprocess_workitemtype":        {groupProcess, "WorkItemType"},
}

// resourceReferences maps a Terraform resource to the fields that hold the ID
// of another Azure DevOps resource managed by this provider. Nested fields use
// dotted Terraform paths. Number-typed ID fields are left out, because
// Crossplane references resolve to strings.
var resourceReferences = map[string]map[string]string{
	"azuredevops_agent_queue":                      {fieldProjectID: tfProject},
	"azuredevops_area":                             {fieldProjectID: tfProject},
	"azuredevops_area_permissions":                 {fieldProjectID: tfProject},
	"azuredevops_branch_policy_auto_reviewers":     {fieldProjectID: tfProject, fieldSettingsScopeRepositoryID: tfGitRepository},
	"azuredevops_branch_policy_build_validation":   {fieldProjectID: tfProject, fieldSettingsScopeRepositoryID: tfGitRepository},
	"azuredevops_branch_policy_comment_resolution": {fieldProjectID: tfProject, fieldSettingsScopeRepositoryID: tfGitRepository},
	"azuredevops_branch_policy_merge_types":        {fieldProjectID: tfProject, fieldSettingsScopeRepositoryID: tfGitRepository},
	"azuredevops_branch_policy_min_reviewers":      {fieldProjectID: tfProject, fieldSettingsScopeRepositoryID: tfGitRepository},
	"azuredevops_branch_policy_status_check":       {fieldProjectID: tfProject, fieldSettingsScopeRepositoryID: tfGitRepository},
	"azuredevops_branch_policy_work_item_linking":  {fieldProjectID: tfProject, fieldSettingsScopeRepositoryID: tfGitRepository},
	tfBuildDefinition:                              {fieldProjectID: tfProject, "repository.repo_id": tfGitRepository},
	"azuredevops_build_definition_permissions":     {"build_definition_id": tfBuildDefinition, fieldProjectID: tfProject},
	"azuredevops_build_folder":                     {fieldProjectID: tfProject},
	"azuredevops_build_folder_permissions":         {fieldProjectID: tfProject},
	"azuredevops_check_approval":                   {fieldProjectID: tfProject},
	"azuredevops_check_branch_control":             {fieldProjectID: tfProject},
	"azuredevops_check_business_hours":             {fieldProjectID: tfProject},
	"azuredevops_check_exclusive_lock":             {fieldProjectID: tfProject},
	"azuredevops_check_required_template":          {fieldProjectID: tfProject},
	"azuredevops_check_rest_api":                   {fieldProjectID: tfProject},
	"azuredevops_dashboard":                        {fieldProjectID: tfProject, "team_id": tfTeam},
	"azuredevops_deployment_group":                 {fieldProjectID: tfProject},
	"azuredevops_elastic_pool":                     {fieldProjectID: tfProject, "service_endpoint_id": tfServiceendpointAzurerm},
	"azuredevops_environment":                      {fieldProjectID: tfProject},
	"azuredevops_environment_resource_kubernetes":  {fieldProjectID: tfProject, "service_endpoint_id": tfServiceendpointKubernetes},
	tfFeed:                                                    {fieldProjectID: tfProject},
	"azuredevops_feed_permission":                             {"feed_id": tfFeed, fieldProjectID: tfProject},
	"azuredevops_feed_retention_policy":                       {"feed_id": tfFeed, fieldProjectID: tfProject},
	"azuredevops_git_permissions":                             {fieldProjectID: tfProject, "repository_id": tfGitRepository},
	tfGitRepository:                                           {"parent_repository_id": tfGitRepository, fieldProjectID: tfProject},
	"azuredevops_git_repository_branch":                       {"repository_id": tfGitRepository},
	"azuredevops_git_repository_file":                         {"repository_id": tfGitRepository},
	"azuredevops_iteration_permissions":                       {fieldProjectID: tfProject},
	"azuredevops_library_permissions":                         {fieldProjectID: tfProject},
	"azuredevops_pipeline_authorization":                      {"pipeline_project_id": tfProject, fieldProjectID: tfProject},
	"azuredevops_project_features":                            {fieldProjectID: tfProject},
	"azuredevops_project_permissions":                         {fieldProjectID: tfProject},
	"azuredevops_project_pipeline_settings":                   {fieldProjectID: tfProject},
	"azuredevops_project_tags":                                {fieldProjectID: tfProject},
	"azuredevops_repository_policy_author_email_pattern":      {fieldProjectID: tfProject, fieldRepositoryIDs: tfGitRepository},
	"azuredevops_repository_policy_case_enforcement":          {fieldProjectID: tfProject, fieldRepositoryIDs: tfGitRepository},
	"azuredevops_repository_policy_check_credentials":         {fieldProjectID: tfProject, fieldRepositoryIDs: tfGitRepository},
	"azuredevops_repository_policy_file_path_pattern":         {fieldProjectID: tfProject, fieldRepositoryIDs: tfGitRepository},
	"azuredevops_repository_policy_max_file_size":             {fieldProjectID: tfProject, fieldRepositoryIDs: tfGitRepository},
	"azuredevops_repository_policy_max_path_length":           {fieldProjectID: tfProject, fieldRepositoryIDs: tfGitRepository},
	"azuredevops_repository_policy_reserved_names":            {fieldProjectID: tfProject, fieldRepositoryIDs: tfGitRepository},
	"azuredevops_resource_authorization":                      {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_argocd":                      {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_artifactory":                 {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_aws":                         {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_azure_service_bus":           {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_azurecr":                     {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_azuredevops":                 {fieldProjectID: tfProject},
	tfServiceendpointAzurerm:                                  {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_bitbucket":                   {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_black_duck":                  {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_checkmarx_one":               {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_checkmarx_sast":              {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_checkmarx_sca":               {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_dockerregistry":              {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_dynamics_lifecycle_services": {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_externaltfs":                 {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_gcp_terraform":               {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_generic":                     {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_generic_git":                 {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_generic_v2":                  {fieldProjectID: tfProject, "shared_project_ids": tfProject},
	"azuredevops_serviceendpoint_github":                      {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_github_enterprise":           {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_gitlab":                      {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_incomingwebhook":             {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_jenkins":                     {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_jfrog_artifactory_v2":        {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_jfrog_distribution_v2":       {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_jfrog_platform_v2":           {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_jfrog_xray_v2":               {fieldProjectID: tfProject},
	tfServiceendpointKubernetes:                               {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_maven":                       {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_nexus":                       {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_npm":                         {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_nuget":                       {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_octopusdeploy":               {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_openshift":                   {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_permissions":                 {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_runpipeline":                 {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_servicefabric":               {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_snyk":                        {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_sonarcloud":                  {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_sonarqube":                   {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_ssh":                         {fieldProjectID: tfProject},
	"azuredevops_serviceendpoint_visualstudiomarketplace":     {fieldProjectID: tfProject},
	"azuredevops_servicehook_permissions":                     {fieldProjectID: tfProject},
	"azuredevops_servicehook_storage_queue_pipelines":         {fieldProjectID: tfProject},
	"azuredevops_servicehook_webhook_tfs":                     {fieldProjectID: tfProject},
	"azuredevops_tagging_permissions":                         {fieldProjectID: tfProject},
	tfTeam:                                                    {fieldProjectID: tfProject},
	"azuredevops_team_administrators":                         {fieldProjectID: tfProject, "team_id": tfTeam},
	"azuredevops_team_members":                                {fieldProjectID: tfProject, "team_id": tfTeam},
	tfVariableGroup:                                           {fieldProjectID: tfProject},
	"azuredevops_variable_group_permissions":                  {fieldProjectID: tfProject, "variable_group_id": tfVariableGroup},
	"azuredevops_variable_group_variable":                     {fieldProjectID: tfProject, "variable_group_id": tfVariableGroup},
	"azuredevops_wiki":                                        {fieldProjectID: tfProject, "repository_id": tfGitRepository},
	"azuredevops_wiki_page":                                   {fieldProjectID: tfProject},
	"azuredevops_workitem":                                    {fieldProjectID: tfProject},
	"azuredevops_workitemquery":                               {"parent_id": tfWorkitemqueryFolder, fieldProjectID: tfProject},
	tfWorkitemqueryFolder:                                     {"parent_id": tfWorkitemqueryFolder, fieldProjectID: tfProject},
	"azuredevops_workitemquery_permissions":                   {fieldProjectID: tfProject},
	"azuredevops_workitemtrackingprocess_control":             {"group_id": tfWorkitemtrackingprocessGroup, fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_field":               {fieldProcessID: tfWorkitemtrackingprocessProcess},
	tfWorkitemtrackingprocessGroup:                            {"page_id": tfWorkitemtrackingprocessPage, fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_inherited_control":   {fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_inherited_page":      {fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_inherited_state":     {fieldProcessID: tfWorkitemtrackingprocessProcess},
	tfWorkitemtrackingprocessPage:                             {fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_process_permissions": {fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_rule":                {fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_state":               {fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_system_control":      {fieldProcessID: tfWorkitemtrackingprocessProcess},
	"azuredevops_workitemtrackingprocess_workitemtype":        {fieldProcessID: tfWorkitemtrackingprocessProcess},
}

// configureResources registers the group, kind and reference configuration
// for every Azure DevOps resource. The same configuration serves both the
// cluster scoped and the namespaced provider, because references are declared
// by Terraform resource name.
func configureResources(p *ujconfig.Provider) {
	for name, gk := range resourceGroupKinds {
		refs := resourceReferences[name]
		p.AddResourceConfigurator(name, func(r *ujconfig.Resource) {
			r.ShortGroup = gk.group
			r.Kind = gk.kind
			for field, target := range refs {
				r.References[field] = ujconfig.Reference{TerraformName: target}
			}
		})
	}
}
