# Examples

These examples are embedded in the generated documentation in `docs/`. Each
one is also a valid configuration you can run with `tofu` against a local build.

`make generate` reads files from these locations:

- `provider/provider.tf`: the provider page (`docs/index.md`)
- `resources/<resource name>/resource.tf`: the resource page
- `resources/<resource name>/import.sh`: the import section of the resource page
- `data-sources/<data source name>/data-source.tf`: the data source page

Other `.tf` files are ignored by the generator.
