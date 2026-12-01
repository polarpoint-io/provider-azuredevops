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

Both cluster-scoped (`*.azuredevops.polarpoint.io`) and namespaced
(`*.azuredevops.m.polarpoint.io`) APIs are generated.

## Supported resources

| Kind | API group | Terraform resource |
|------|-----------|--------------------|
| `Project` | `project.azuredevops.polarpoint.io` | `azuredevops_project` |

More resources are added by listing them in `config/external_name.go` and,
where needed, adding a configurator under `config/<scope>/<group>/`.

## Getting started

Install the provider:

```console
kubectl apply -f examples/install.yaml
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
