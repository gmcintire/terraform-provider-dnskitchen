# terraform-provider-dnskitchen

Terraform and OpenTofu provider for [DNS Kitchen](https://dns.kitchen). It manages zones and resource records through the [DNS Kitchen API](https://dns.kitchen/api).

| Kind | Name | Purpose |
|------|------|---------|
| Resource | `dnskitchen_zone` | Create and delete zones |
| Resource | `dnskitchen_zone_record` | Create, change and delete records |
| Data source | `dnskitchen_zone` | Read zone details and record counts |
| Data source | `dnskitchen_zone_records` | List records, filtered by name and type |

Full attribute reference lives in [docs/](docs/index.md).

## Usage

```terraform
terraform {
  required_providers {
    dnskitchen = {
      source = "gmcintire/dnskitchen"
    }
  }
}

provider "dnskitchen" {} # reads DNSKITCHEN_API_KEY

resource "dnskitchen_zone" "example" {
  name = "example.com"
}

resource "dnskitchen_zone_record" "www" {
  zone_name = dnskitchen_zone.example.name
  name      = "www"
  type      = "A"
  data      = "192.0.2.10"
  ttl       = 300
}
```

Record names are relative to the zone. Use `""` (the default) for the apex. DNS Kitchen may assign a new record `id` on a change, so plans show `id` as known after apply.

## Development

Requires Go 1.27 and either OpenTofu or Terraform on `PATH`.

```shell
make test     # all tests, against an in-memory fake of the API
make build    # ./terraform-provider-dnskitchen
make install  # into $GOPATH/bin
```

The tests run real `plan` and `apply` cycles through the CLI. They need no API key and make no network calls.

Acceptance tests run against the live API. They create `tfacc-*` records and one apex TXT record in an existing zone, then delete them:

```shell
DNSKITCHEN_API_KEY=... DNSKITCHEN_TEST_ZONE=example.com make testacc
```

Add `DNSKITCHEN_TEST_CREATE_ZONE=1` to also create and delete a throwaway `tfacc-*.invalid` zone. It takes one zone slot for a few seconds.

To use a local build, add a dev override to `~/.terraformrc` (Terraform) or `~/.tofurc` (OpenTofu):

```hcl
provider_installation {
  dev_overrides {
    "gmcintire/dnskitchen" = "/path/to/go/bin"
  }
  direct {}
}
```

## Releasing

Push a `vX.Y.Z` tag on `main`. `.github/workflows/release.yml` runs GoReleaser, which builds the archives and signs the checksum file with GPG. The Terraform Registry picks up the GitHub release.

The workflow needs 2 repository secrets: `GPG_PRIVATE_KEY` (armored private key) and `PASSPHRASE`. The matching public key must be added under Signing Keys in the Terraform Registry settings.
