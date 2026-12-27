# OpenTofu Provider for Open Collective

An [OpenTofu](https://opentofu.org) provider for managing
[Open Collective](https://opencollective.com) collectives and their teams
through the [Open Collective GraphQL API v2](https://graphql-docs-v2.opencollective.com).

## Features

| Type        | Name                                                                      | Description                                                         |
|-------------|---------------------------------------------------------------------------|---------------------------------------------------------------------|
| Resource    | [`opencollective_collective`](docs/resources/collective.md)               | Create, update, archive or delete a collective and apply to a host. |
| Resource    | [`opencollective_collective_member`](docs/resources/collective_member.md) | Invite and manage admins, core contributors and accountants.        |
| Data source | [`opencollective_collective`](docs/data-sources/collective.md)            | Look up a collective by ID, slug or GitHub handle.                  |

## Requirements

- [OpenTofu](https://opentofu.org/docs/intro/install/). CI tests against 1.12 and 1.13.
- An Open Collective [personal token](https://documentation.opencollective.com/development/personal-tokens) with the `account` scope, for anything other than reading public data.

The provider uses plugin protocol 6, so Terraform >= 1.0 should also work,
but only OpenTofu is tested.

## Usage

```hcl
terraform {
  required_providers {
    opencollective = {
      source = "smillerdev/opencollective"
    }
  }
}

provider "opencollective" {
  # Or set OPENCOLLECTIVE_PERSONAL_TOKEN.
  personal_token = var.opencollective_personal_token
}

resource "opencollective_collective" "example" {
  name        = "My Project"
  slug        = "my-project"
  description = "Sustaining my open source project"
  host_slug   = "opensource"

  # Collectives with financial activity cannot be deleted; archive instead.
  archive_on_destroy = true
}

resource "opencollective_collective_member" "jane" {
  collective_id = opencollective_collective.example.id
  member_slug   = "jane-doe"
  role          = "ADMIN"
}

data "opencollective_collective" "babel" {
  slug = "babel"
}
```

### Provider configuration

| Argument         | Environment variable            | Description                                                                                                  |
|------------------|---------------------------------|--------------------------------------------------------------------------------------------------------------|
| `personal_token` | `OPENCOLLECTIVE_PERSONAL_TOKEN` | Personal token, sent as the `Personal-Token` header. Without it, only public data can be read.               |
| `endpoint`       | `OPENCOLLECTIVE_ENDPOINT`       | GraphQL endpoint. Defaults to `https://api.opencollective.com/graphql/v2`. Point it at staging for testing. |

### Things to know

- **Host applications need approval.** Setting `host_slug` applies to the fiscal host. The host still has to approve it; check `host_application_status`. Changing `host_slug` removes the current host, which pauses (but does not cancel) recurring contributions.
- **Members are invited, not added.** A new `opencollective_collective_member` has `status = "INVITED"` until the invitee accepts it, then `ACTIVE`. If the invitation is declined or the member is removed outside OpenTofu, the resource drops out of state and the next apply sends a new invitation. Managing members requires a token belonging to an admin of the collective.
- **Deleting collectives.** Collectives with financial activity cannot be deleted. Set `archive_on_destroy = true` to archive them on destroy instead.

### Importing

```shell
# Collectives, by public ID or slug
tofu import opencollective_collective.example my-project

# Members, as <collective id or slug>/<member slug>
tofu import opencollective_collective_member.jane my-project/jane-doe
```

`import` blocks work too, with the same IDs. Full reference documentation
lives in [`docs/`](docs/index.md).

## Development

Requires [Go](https://go.dev/doc/install) (see `go.mod` for the version) and
`tofu` on your `PATH`.

| Command         | Description                                                    |
|-----------------|----------------------------------------------------------------|
| `make build`    | Build the provider.                                            |
| `make install`  | Build and install the provider binary into `$GOPATH/bin`.      |
| `make fmt`      | Format the Go code.                                            |
| `make lint`     | Run [golangci-lint](https://golangci-lint.run).                |
| `make test`     | Run unit tests.                                                |
| `make testacc`  | Run acceptance tests against OpenTofu.                         |
| `make generate` | Format the examples and regenerate `docs/`.                    |

### Tests

`make testacc` runs the acceptance tests with the `tofu` on your `PATH`
(override with `make testacc TOFU=/path/to/tofu`). They don't need
credentials. The resource tests run against an in-process fake of the Open
Collective API (`internal/provider/fake_api_test.go`), so they create nothing
real. The data source tests read the public `babel` collective from the live
API, so they need network access.

### Documentation

`docs/` is generated by
[tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs) from the
schema descriptions in `internal/provider/`, the examples in `examples/` and
the page layouts in `templates/`. Edit those, not the generated files, then
run `make generate`. CI fails if `docs/` is out of date.

### Using a local build

Run `make install`, then add a
[development override](https://opentofu.org/docs/cli/config/config-file/#development-overrides-for-provider-developers)
to `~/.tofurc`:

```hcl
provider_installation {
  dev_overrides {
    "registry.opentofu.org/smillerdev/opencollective" = "/path/to/your/go/bin"
  }
  direct {}
}
```

### Releasing

1. Move the `Unreleased` entries in `CHANGELOG.md` under the new version.
2. Push a `v*` tag, e.g. `v0.1.0`.

The `Release` workflow runs GoReleaser, which builds the binaries, signs the
checksums with the GPG key in the `GPG_PRIVATE_KEY` and `PASSPHRASE` secrets,
and publishes a GitHub release. The OpenTofu Registry picks up new releases
automatically.

The provider and its signing key are registered once by
[submitting them to the OpenTofu Registry](https://github.com/opentofu/registry#adding-providers-modules-or-gpg-keys-to-the-opentofu-registry)
through its issue forms.

## License

[MPL-2.0](LICENSE)
