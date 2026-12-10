# provider-azuredevops

![provider-azuredevops](docs/images/hero.svg)

> [!IMPORTANT]
> **Unofficial provider.** This is a community project. It is not made, approved, endorsed or
> supported by Microsoft. "Azure DevOps" is a trademark of its owner and is used here only to
> describe what the provider manages. Use it at your own risk.

> [!WARNING]
> **Alpha.** Every kind is `v1alpha1` and has not yet been run against a live Azure DevOps
> organization. Try it on a test organization before relying on it.

`provider-azuredevops` is a [Crossplane](https://crossplane.io/) provider for
Azure DevOps. It is built with [Upjet](https://github.com/crossplane/upjet)
from the [microsoft/azuredevops](https://registry.terraform.io/providers/microsoft/azuredevops/latest/docs)
Terraform provider (currently v1.16.0) and exposes XRM-conformant managed
resources for the Azure DevOps API.

## Supported resources

All 131 resources of the Terraform provider are generated, in 14 API groups. Every kind is served cluster scoped (`<group>.azuredevops.polarpoint.io`) and namespaced (`<group>.azuredevops.m.polarpoint.io`), so there are 262 managed resource CRDs.

| Group | Covers | Kinds |
|-------|--------|-------|
| `project` | Projects, areas, features and project-level permissions | `Area`, `AreaPermissions`, `Features`, `IterationPermissions`, `Permissions`, `PipelineSettings`, `Project`, `TaggingPermissions`, `Tags` |
| `git` | Repositories, branches, files and Git permissions | `Permissions`, `Repository`, `RepositoryBranch`, `RepositoryFile` |
| `policy` | Branch and repository policies | `BranchAutoReviewers`, `BranchBuildValidation`, `BranchCommentResolution`, `BranchMergeTypes`, `BranchMinReviewers`, `BranchStatusCheck`, `BranchWorkItemLinking`, `RepositoryAuthorEmailPattern`, `RepositoryCaseEnforcement`, `RepositoryCheckCredentials`, `RepositoryFilePathPattern`, `RepositoryMaxFileSize`, `RepositoryMaxPathLength`, `RepositoryReservedNames` |
| `build` | Build definitions (pipelines) and folders | `Definition`, `DefinitionPermissions`, `Folder`, `FolderPermissions` |
| `pipeline` | Agent pools and queues, environments, checks, variable groups and pipeline authorizations | `AgentPool`, `AgentQueue`, `CheckApproval`, `CheckBranchControl`, `CheckBusinessHours`, `CheckExclusiveLock`, `CheckRESTAPI`, `CheckRequiredTemplate`, `DeploymentGroup`, `ElasticPool`, `Environment`, `EnvironmentResourceKubernetes`, `LibraryPermissions`, `PipelineAuthorization`, `ResourceAuthorization`, `VariableGroup`, `VariableGroupPermissions`, `VariableGroupVariable` |
| `serviceendpoint` | Service connections | `AWS`, `ArgoCD`, `Artifactory`, `AzureCR`, `AzureDevOps`, `AzureRM`, `AzureServiceBus`, `Bitbucket`, `BlackDuck`, `CheckmarxOne`, `CheckmarxSAST`, `CheckmarxSCA`, `DockerRegistry`, `DynamicsLifecycleServices`, `ExternalTFS`, `GCPTerraform`, `Generic`, `GenericGit`, `GenericV2`, `GitHub`, `GitHubEnterprise`, `GitLab`, `IncomingWebhook`, `JFrogArtifactoryV2`, `JFrogDistributionV2`, `JFrogPlatformV2`, `JFrogXrayV2`, `Jenkins`, `Kubernetes`, `Maven`, `NPM`, `Nexus`, `NuGet`, `OctopusDeploy`, `OpenShift`, `Permissions`, `RunPipeline`, `SSH`, `ServiceFabric`, `Snyk`, `SonarCloud`, `SonarQube`, `VisualStudioMarketplace` |
| `identity` | Groups, memberships, entitlements and security permissions | `Group`, `GroupEntitlement`, `GroupMembership`, `SecurityPermissions`, `SecurityRoleAssignment`, `ServicePrincipalEntitlement`, `UserEntitlement` |
| `team` | Teams, their members and administrators, and dashboards | `Administrators`, `Dashboard`, `Members`, `Team` |
| `feed` | Artifacts feeds | `Feed`, `Permission`, `RetentionPolicy` |
| `wiki` | Wikis and wiki pages | `Page`, `Wiki` |
| `workitem` | Work items, queries and fields | `Field`, `Query`, `QueryFolder`, `QueryPermissions`, `WorkItem` |
| `process` | Inherited process customization | `Control`, `Field`, `Group`, `InheritedControl`, `InheritedPage`, `InheritedState`, `Page`, `PickList`, `Process`, `ProcessPermissions`, `Rule`, `State`, `SystemControl`, `WorkItemType` |
| `servicehook` | Service hooks | `Permissions`, `StorageQueuePipelines`, `WebhookTFS` |
| `organization` | Organization extensions | `Extension` |

References between resources are resolved for project, repository, build definition, team, feed, variable group, query folder and process IDs, so a manifest can point at another managed resource with `projectIdRef` or `projectIdSelector` (and the equivalents for other fields) instead of a hard-coded ID.

Every kind uses the Terraform resource ID as its external name. To import an existing object, set the `crossplane.io/external-name` annotation to the import ID given in the [Terraform provider docs](https://registry.terraform.io/providers/microsoft/azuredevops/latest/docs) for that resource.

The `examples-generated/` directory has an example manifest for every kind.

## Where to get it

| | Location |
|---|---|
| Crossplane package | [`ghcr.io/polarpoint-io/provider-azuredevops`](https://github.com/polarpoint-io/provider-azuredevops/pkgs/container/provider-azuredevops) |
| Latest version | `v0.1.0` |
| Source | [github.com/polarpoint-io/provider-azuredevops](https://github.com/polarpoint-io/provider-azuredevops) |

The package is public, so no image pull secret is needed. New versions are
published to the same location by the *Publish Provider Package* workflow.

## Getting started

Install the provider:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: provider-azuredevops
spec:
  package: ghcr.io/polarpoint-io/provider-azuredevops:v0.1.0
```

or apply the same manifest from this repository:

```console
kubectl apply -f examples/install.yaml
```

With the Crossplane CLI:

```console
crossplane xpkg install provider ghcr.io/polarpoint-io/provider-azuredevops:v0.1.0
```

Create a credentials secret and a `ProviderConfig`. The secret holds a JSON
object whose keys are passed to the Terraform provider. A personal access
token is the simplest option:

```json
{
  "org_service_url": "https://dev.azure.com/<your-org>",
  "personal_access_token": "<pat>"
}
```

Service principal (`client_id`, `client_secret`, `tenant_id`), certificate
(`client_certificate`, `client_certificate_password`) and OIDC (`oidc_token`)
keys are also accepted. See `examples/cluster/providerconfig/` and
`examples/cluster/project/` for complete manifests.

## End-to-end tests

The manifests under `examples/` are curated for [uptest](https://github.com/crossplane/uptest).
Each file is self-contained: it creates its own project with a random name, so tests can run
side by side and clean up after themselves.

| Example | Kinds exercised |
|---------|-----------------|
| `examples/cluster/project/project.yaml` | `Project` |
| `examples/namespaced/project/project.yaml` | namespaced `Project` with a `ClusterProviderConfig` |
| `examples/cluster/git/repository.yaml` | `Repository` referencing a `Project` |
| `examples/cluster/policy/branchminreviewers.yaml` | `BranchMinReviewers` referencing a `Repository` and `Project` |
| `examples/cluster/pipeline/variablegroup.yaml` | `VariableGroup` referencing a `Project` |
| `examples/cluster/build/folder.yaml` | build `Folder` referencing a `Project` |

To run them in CI, add a repository secret named `UPTEST_CLOUD_CREDENTIALS` holding the
credentials JSON shown above, for a test organization. Then comment on a pull request with:

```text
/test-examples="examples/cluster/project/project.yaml"
```

A comma-separated list of files or directories runs several examples. To run them locally
against a kind cluster:

```console
export UPTEST_CLOUD_CREDENTIALS='{"org_service_url":"https://dev.azure.com/<org>","personal_access_token":"<pat>"}'
make e2e UPTEST_EXAMPLE_LIST=examples/cluster/project/project.yaml
```

The personal access token needs full access, or at least read, write and manage scopes for
Project and Team, Code, Build, and Variable Groups.

## Developing

Regenerate the schema, CRDs and controllers:

```console
make generate
```

Run against a Kubernetes cluster:

```console
make run
```

Build, push, and install:

```console
make all
```

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/polarpoint-io/provider-azuredevops/issues).
