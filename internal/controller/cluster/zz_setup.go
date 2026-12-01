// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	definition "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/build/definition"
	definitionpermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/build/definitionpermissions"
	folder "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/build/folder"
	folderpermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/build/folderpermissions"
	feed "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/feed/feed"
	permission "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/feed/permission"
	retentionpolicy "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/feed/retentionpolicy"
	permissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/git/permissions"
	repository "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/git/repository"
	repositorybranch "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/git/repositorybranch"
	repositoryfile "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/git/repositoryfile"
	group "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/identity/group"
	groupentitlement "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/identity/groupentitlement"
	groupmembership "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/identity/groupmembership"
	securitypermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/identity/securitypermissions"
	securityroleassignment "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/identity/securityroleassignment"
	serviceprincipalentitlement "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/identity/serviceprincipalentitlement"
	userentitlement "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/identity/userentitlement"
	extension "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/organization/extension"
	agentpool "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/agentpool"
	agentqueue "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/agentqueue"
	checkapproval "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/checkapproval"
	checkbranchcontrol "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/checkbranchcontrol"
	checkbusinesshours "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/checkbusinesshours"
	checkexclusivelock "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/checkexclusivelock"
	checkrequiredtemplate "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/checkrequiredtemplate"
	checkrestapi "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/checkrestapi"
	deploymentgroup "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/deploymentgroup"
	elasticpool "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/elasticpool"
	environment "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/environment"
	environmentresourcekubernetes "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/environmentresourcekubernetes"
	librarypermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/librarypermissions"
	pipelineauthorization "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/pipelineauthorization"
	resourceauthorization "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/resourceauthorization"
	variablegroup "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/variablegroup"
	variablegrouppermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/variablegrouppermissions"
	variablegroupvariable "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/pipeline/variablegroupvariable"
	branchautoreviewers "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/branchautoreviewers"
	branchbuildvalidation "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/branchbuildvalidation"
	branchcommentresolution "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/branchcommentresolution"
	branchmergetypes "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/branchmergetypes"
	branchminreviewers "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/branchminreviewers"
	branchstatuscheck "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/branchstatuscheck"
	branchworkitemlinking "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/branchworkitemlinking"
	repositoryauthoremailpattern "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/repositoryauthoremailpattern"
	repositorycaseenforcement "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/repositorycaseenforcement"
	repositorycheckcredentials "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/repositorycheckcredentials"
	repositoryfilepathpattern "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/repositoryfilepathpattern"
	repositorymaxfilesize "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/repositorymaxfilesize"
	repositorymaxpathlength "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/repositorymaxpathlength"
	repositoryreservednames "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/policy/repositoryreservednames"
	control "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/control"
	field "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/field"
	groupprocess "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/group"
	inheritedcontrol "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/inheritedcontrol"
	inheritedpage "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/inheritedpage"
	inheritedstate "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/inheritedstate"
	page "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/page"
	picklist "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/picklist"
	process "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/process"
	processpermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/processpermissions"
	rule "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/rule"
	state "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/state"
	systemcontrol "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/systemcontrol"
	workitemtype "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/process/workitemtype"
	area "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/area"
	areapermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/areapermissions"
	features "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/features"
	iterationpermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/iterationpermissions"
	permissionsproject "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/permissions"
	pipelinesettings "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/pipelinesettings"
	project "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/project"
	taggingpermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/taggingpermissions"
	tags "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/project/tags"
	providerconfig "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/providerconfig"
	argocd "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/argocd"
	artifactory "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/artifactory"
	aws "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/aws"
	azurecr "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/azurecr"
	azuredevops "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/azuredevops"
	azurerm "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/azurerm"
	azureservicebus "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/azureservicebus"
	bitbucket "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/bitbucket"
	blackduck "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/blackduck"
	checkmarxone "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/checkmarxone"
	checkmarxsast "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/checkmarxsast"
	checkmarxsca "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/checkmarxsca"
	dockerregistry "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/dockerregistry"
	dynamicslifecycleservices "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/dynamicslifecycleservices"
	externaltfs "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/externaltfs"
	gcpterraform "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/gcpterraform"
	generic "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/generic"
	genericgit "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/genericgit"
	genericv2 "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/genericv2"
	github "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/github"
	githubenterprise "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/githubenterprise"
	gitlab "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/gitlab"
	incomingwebhook "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/incomingwebhook"
	jenkins "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/jenkins"
	jfrogartifactoryv2 "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/jfrogartifactoryv2"
	jfrogdistributionv2 "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/jfrogdistributionv2"
	jfrogplatformv2 "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/jfrogplatformv2"
	jfrogxrayv2 "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/jfrogxrayv2"
	kubernetes "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/kubernetes"
	maven "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/maven"
	nexus "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/nexus"
	npm "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/npm"
	nuget "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/nuget"
	octopusdeploy "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/octopusdeploy"
	openshift "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/openshift"
	permissionsserviceendpoint "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/permissions"
	runpipeline "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/runpipeline"
	servicefabric "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/servicefabric"
	snyk "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/snyk"
	sonarcloud "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/sonarcloud"
	sonarqube "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/sonarqube"
	ssh "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/ssh"
	visualstudiomarketplace "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/serviceendpoint/visualstudiomarketplace"
	permissionsservicehook "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/servicehook/permissions"
	storagequeuepipelines "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/servicehook/storagequeuepipelines"
	webhooktfs "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/servicehook/webhooktfs"
	administrators "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/team/administrators"
	dashboard "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/team/dashboard"
	members "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/team/members"
	team "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/team/team"
	pagewiki "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/wiki/page"
	wiki "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/wiki/wiki"
	fieldworkitem "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/workitem/field"
	query "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/workitem/query"
	queryfolder "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/workitem/queryfolder"
	querypermissions "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/workitem/querypermissions"
	workitem "github.com/polarpoint-io/provider-azuredevops/internal/controller/cluster/workitem/workitem"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		definition.Setup,
		definitionpermissions.Setup,
		folder.Setup,
		folderpermissions.Setup,
		feed.Setup,
		permission.Setup,
		retentionpolicy.Setup,
		permissions.Setup,
		repository.Setup,
		repositorybranch.Setup,
		repositoryfile.Setup,
		group.Setup,
		groupentitlement.Setup,
		groupmembership.Setup,
		securitypermissions.Setup,
		securityroleassignment.Setup,
		serviceprincipalentitlement.Setup,
		userentitlement.Setup,
		extension.Setup,
		agentpool.Setup,
		agentqueue.Setup,
		checkapproval.Setup,
		checkbranchcontrol.Setup,
		checkbusinesshours.Setup,
		checkexclusivelock.Setup,
		checkrequiredtemplate.Setup,
		checkrestapi.Setup,
		deploymentgroup.Setup,
		elasticpool.Setup,
		environment.Setup,
		environmentresourcekubernetes.Setup,
		librarypermissions.Setup,
		pipelineauthorization.Setup,
		resourceauthorization.Setup,
		variablegroup.Setup,
		variablegrouppermissions.Setup,
		variablegroupvariable.Setup,
		branchautoreviewers.Setup,
		branchbuildvalidation.Setup,
		branchcommentresolution.Setup,
		branchmergetypes.Setup,
		branchminreviewers.Setup,
		branchstatuscheck.Setup,
		branchworkitemlinking.Setup,
		repositoryauthoremailpattern.Setup,
		repositorycaseenforcement.Setup,
		repositorycheckcredentials.Setup,
		repositoryfilepathpattern.Setup,
		repositorymaxfilesize.Setup,
		repositorymaxpathlength.Setup,
		repositoryreservednames.Setup,
		control.Setup,
		field.Setup,
		groupprocess.Setup,
		inheritedcontrol.Setup,
		inheritedpage.Setup,
		inheritedstate.Setup,
		page.Setup,
		picklist.Setup,
		process.Setup,
		processpermissions.Setup,
		rule.Setup,
		state.Setup,
		systemcontrol.Setup,
		workitemtype.Setup,
		area.Setup,
		areapermissions.Setup,
		features.Setup,
		iterationpermissions.Setup,
		permissionsproject.Setup,
		pipelinesettings.Setup,
		project.Setup,
		taggingpermissions.Setup,
		tags.Setup,
		providerconfig.Setup,
		argocd.Setup,
		artifactory.Setup,
		aws.Setup,
		azurecr.Setup,
		azuredevops.Setup,
		azurerm.Setup,
		azureservicebus.Setup,
		bitbucket.Setup,
		blackduck.Setup,
		checkmarxone.Setup,
		checkmarxsast.Setup,
		checkmarxsca.Setup,
		dockerregistry.Setup,
		dynamicslifecycleservices.Setup,
		externaltfs.Setup,
		gcpterraform.Setup,
		generic.Setup,
		genericgit.Setup,
		genericv2.Setup,
		github.Setup,
		githubenterprise.Setup,
		gitlab.Setup,
		incomingwebhook.Setup,
		jenkins.Setup,
		jfrogartifactoryv2.Setup,
		jfrogdistributionv2.Setup,
		jfrogplatformv2.Setup,
		jfrogxrayv2.Setup,
		kubernetes.Setup,
		maven.Setup,
		nexus.Setup,
		npm.Setup,
		nuget.Setup,
		octopusdeploy.Setup,
		openshift.Setup,
		permissionsserviceendpoint.Setup,
		runpipeline.Setup,
		servicefabric.Setup,
		snyk.Setup,
		sonarcloud.Setup,
		sonarqube.Setup,
		ssh.Setup,
		visualstudiomarketplace.Setup,
		permissionsservicehook.Setup,
		storagequeuepipelines.Setup,
		webhooktfs.Setup,
		administrators.Setup,
		dashboard.Setup,
		members.Setup,
		team.Setup,
		pagewiki.Setup,
		wiki.Setup,
		fieldworkitem.Setup,
		query.Setup,
		queryfolder.Setup,
		querypermissions.Setup,
		workitem.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		definition.SetupGated,
		definitionpermissions.SetupGated,
		folder.SetupGated,
		folderpermissions.SetupGated,
		feed.SetupGated,
		permission.SetupGated,
		retentionpolicy.SetupGated,
		permissions.SetupGated,
		repository.SetupGated,
		repositorybranch.SetupGated,
		repositoryfile.SetupGated,
		group.SetupGated,
		groupentitlement.SetupGated,
		groupmembership.SetupGated,
		securitypermissions.SetupGated,
		securityroleassignment.SetupGated,
		serviceprincipalentitlement.SetupGated,
		userentitlement.SetupGated,
		extension.SetupGated,
		agentpool.SetupGated,
		agentqueue.SetupGated,
		checkapproval.SetupGated,
		checkbranchcontrol.SetupGated,
		checkbusinesshours.SetupGated,
		checkexclusivelock.SetupGated,
		checkrequiredtemplate.SetupGated,
		checkrestapi.SetupGated,
		deploymentgroup.SetupGated,
		elasticpool.SetupGated,
		environment.SetupGated,
		environmentresourcekubernetes.SetupGated,
		librarypermissions.SetupGated,
		pipelineauthorization.SetupGated,
		resourceauthorization.SetupGated,
		variablegroup.SetupGated,
		variablegrouppermissions.SetupGated,
		variablegroupvariable.SetupGated,
		branchautoreviewers.SetupGated,
		branchbuildvalidation.SetupGated,
		branchcommentresolution.SetupGated,
		branchmergetypes.SetupGated,
		branchminreviewers.SetupGated,
		branchstatuscheck.SetupGated,
		branchworkitemlinking.SetupGated,
		repositoryauthoremailpattern.SetupGated,
		repositorycaseenforcement.SetupGated,
		repositorycheckcredentials.SetupGated,
		repositoryfilepathpattern.SetupGated,
		repositorymaxfilesize.SetupGated,
		repositorymaxpathlength.SetupGated,
		repositoryreservednames.SetupGated,
		control.SetupGated,
		field.SetupGated,
		groupprocess.SetupGated,
		inheritedcontrol.SetupGated,
		inheritedpage.SetupGated,
		inheritedstate.SetupGated,
		page.SetupGated,
		picklist.SetupGated,
		process.SetupGated,
		processpermissions.SetupGated,
		rule.SetupGated,
		state.SetupGated,
		systemcontrol.SetupGated,
		workitemtype.SetupGated,
		area.SetupGated,
		areapermissions.SetupGated,
		features.SetupGated,
		iterationpermissions.SetupGated,
		permissionsproject.SetupGated,
		pipelinesettings.SetupGated,
		project.SetupGated,
		taggingpermissions.SetupGated,
		tags.SetupGated,
		providerconfig.SetupGated,
		argocd.SetupGated,
		artifactory.SetupGated,
		aws.SetupGated,
		azurecr.SetupGated,
		azuredevops.SetupGated,
		azurerm.SetupGated,
		azureservicebus.SetupGated,
		bitbucket.SetupGated,
		blackduck.SetupGated,
		checkmarxone.SetupGated,
		checkmarxsast.SetupGated,
		checkmarxsca.SetupGated,
		dockerregistry.SetupGated,
		dynamicslifecycleservices.SetupGated,
		externaltfs.SetupGated,
		gcpterraform.SetupGated,
		generic.SetupGated,
		genericgit.SetupGated,
		genericv2.SetupGated,
		github.SetupGated,
		githubenterprise.SetupGated,
		gitlab.SetupGated,
		incomingwebhook.SetupGated,
		jenkins.SetupGated,
		jfrogartifactoryv2.SetupGated,
		jfrogdistributionv2.SetupGated,
		jfrogplatformv2.SetupGated,
		jfrogxrayv2.SetupGated,
		kubernetes.SetupGated,
		maven.SetupGated,
		nexus.SetupGated,
		npm.SetupGated,
		nuget.SetupGated,
		octopusdeploy.SetupGated,
		openshift.SetupGated,
		permissionsserviceendpoint.SetupGated,
		runpipeline.SetupGated,
		servicefabric.SetupGated,
		snyk.SetupGated,
		sonarcloud.SetupGated,
		sonarqube.SetupGated,
		ssh.SetupGated,
		visualstudiomarketplace.SetupGated,
		permissionsservicehook.SetupGated,
		storagequeuepipelines.SetupGated,
		webhooktfs.SetupGated,
		administrators.SetupGated,
		dashboard.SetupGated,
		members.SetupGated,
		team.SetupGated,
		pagewiki.SetupGated,
		wiki.SetupGated,
		fieldworkitem.SetupGated,
		query.SetupGated,
		queryfolder.SetupGated,
		querypermissions.SetupGated,
		workitem.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		definition.SetupWebhookWithManager,
		definitionpermissions.SetupWebhookWithManager,
		folder.SetupWebhookWithManager,
		folderpermissions.SetupWebhookWithManager,
		feed.SetupWebhookWithManager,
		permission.SetupWebhookWithManager,
		retentionpolicy.SetupWebhookWithManager,
		permissions.SetupWebhookWithManager,
		repository.SetupWebhookWithManager,
		repositorybranch.SetupWebhookWithManager,
		repositoryfile.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		groupentitlement.SetupWebhookWithManager,
		groupmembership.SetupWebhookWithManager,
		securitypermissions.SetupWebhookWithManager,
		securityroleassignment.SetupWebhookWithManager,
		serviceprincipalentitlement.SetupWebhookWithManager,
		userentitlement.SetupWebhookWithManager,
		extension.SetupWebhookWithManager,
		agentpool.SetupWebhookWithManager,
		agentqueue.SetupWebhookWithManager,
		checkapproval.SetupWebhookWithManager,
		checkbranchcontrol.SetupWebhookWithManager,
		checkbusinesshours.SetupWebhookWithManager,
		checkexclusivelock.SetupWebhookWithManager,
		checkrequiredtemplate.SetupWebhookWithManager,
		checkrestapi.SetupWebhookWithManager,
		deploymentgroup.SetupWebhookWithManager,
		elasticpool.SetupWebhookWithManager,
		environment.SetupWebhookWithManager,
		environmentresourcekubernetes.SetupWebhookWithManager,
		librarypermissions.SetupWebhookWithManager,
		pipelineauthorization.SetupWebhookWithManager,
		resourceauthorization.SetupWebhookWithManager,
		variablegroup.SetupWebhookWithManager,
		variablegrouppermissions.SetupWebhookWithManager,
		variablegroupvariable.SetupWebhookWithManager,
		branchautoreviewers.SetupWebhookWithManager,
		branchbuildvalidation.SetupWebhookWithManager,
		branchcommentresolution.SetupWebhookWithManager,
		branchmergetypes.SetupWebhookWithManager,
		branchminreviewers.SetupWebhookWithManager,
		branchstatuscheck.SetupWebhookWithManager,
		branchworkitemlinking.SetupWebhookWithManager,
		repositoryauthoremailpattern.SetupWebhookWithManager,
		repositorycaseenforcement.SetupWebhookWithManager,
		repositorycheckcredentials.SetupWebhookWithManager,
		repositoryfilepathpattern.SetupWebhookWithManager,
		repositorymaxfilesize.SetupWebhookWithManager,
		repositorymaxpathlength.SetupWebhookWithManager,
		repositoryreservednames.SetupWebhookWithManager,
		control.SetupWebhookWithManager,
		field.SetupWebhookWithManager,
		groupprocess.SetupWebhookWithManager,
		inheritedcontrol.SetupWebhookWithManager,
		inheritedpage.SetupWebhookWithManager,
		inheritedstate.SetupWebhookWithManager,
		page.SetupWebhookWithManager,
		picklist.SetupWebhookWithManager,
		process.SetupWebhookWithManager,
		processpermissions.SetupWebhookWithManager,
		rule.SetupWebhookWithManager,
		state.SetupWebhookWithManager,
		systemcontrol.SetupWebhookWithManager,
		workitemtype.SetupWebhookWithManager,
		area.SetupWebhookWithManager,
		areapermissions.SetupWebhookWithManager,
		features.SetupWebhookWithManager,
		iterationpermissions.SetupWebhookWithManager,
		permissionsproject.SetupWebhookWithManager,
		pipelinesettings.SetupWebhookWithManager,
		project.SetupWebhookWithManager,
		taggingpermissions.SetupWebhookWithManager,
		tags.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		argocd.SetupWebhookWithManager,
		artifactory.SetupWebhookWithManager,
		aws.SetupWebhookWithManager,
		azurecr.SetupWebhookWithManager,
		azuredevops.SetupWebhookWithManager,
		azurerm.SetupWebhookWithManager,
		azureservicebus.SetupWebhookWithManager,
		bitbucket.SetupWebhookWithManager,
		blackduck.SetupWebhookWithManager,
		checkmarxone.SetupWebhookWithManager,
		checkmarxsast.SetupWebhookWithManager,
		checkmarxsca.SetupWebhookWithManager,
		dockerregistry.SetupWebhookWithManager,
		dynamicslifecycleservices.SetupWebhookWithManager,
		externaltfs.SetupWebhookWithManager,
		gcpterraform.SetupWebhookWithManager,
		generic.SetupWebhookWithManager,
		genericgit.SetupWebhookWithManager,
		genericv2.SetupWebhookWithManager,
		github.SetupWebhookWithManager,
		githubenterprise.SetupWebhookWithManager,
		gitlab.SetupWebhookWithManager,
		incomingwebhook.SetupWebhookWithManager,
		jenkins.SetupWebhookWithManager,
		jfrogartifactoryv2.SetupWebhookWithManager,
		jfrogdistributionv2.SetupWebhookWithManager,
		jfrogplatformv2.SetupWebhookWithManager,
		jfrogxrayv2.SetupWebhookWithManager,
		kubernetes.SetupWebhookWithManager,
		maven.SetupWebhookWithManager,
		nexus.SetupWebhookWithManager,
		npm.SetupWebhookWithManager,
		nuget.SetupWebhookWithManager,
		octopusdeploy.SetupWebhookWithManager,
		openshift.SetupWebhookWithManager,
		permissionsserviceendpoint.SetupWebhookWithManager,
		runpipeline.SetupWebhookWithManager,
		servicefabric.SetupWebhookWithManager,
		snyk.SetupWebhookWithManager,
		sonarcloud.SetupWebhookWithManager,
		sonarqube.SetupWebhookWithManager,
		ssh.SetupWebhookWithManager,
		visualstudiomarketplace.SetupWebhookWithManager,
		permissionsservicehook.SetupWebhookWithManager,
		storagequeuepipelines.SetupWebhookWithManager,
		webhooktfs.SetupWebhookWithManager,
		administrators.SetupWebhookWithManager,
		dashboard.SetupWebhookWithManager,
		members.SetupWebhookWithManager,
		team.SetupWebhookWithManager,
		pagewiki.SetupWebhookWithManager,
		wiki.SetupWebhookWithManager,
		fieldworkitem.SetupWebhookWithManager,
		query.SetupWebhookWithManager,
		queryfolder.SetupWebhookWithManager,
		querypermissions.SetupWebhookWithManager,
		workitem.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
