---
page_title: "DNS Kitchen Provider"
description: |-
  Manages zones and resource records on DNS Kitchen.
---

# DNS Kitchen Provider

Manages zones and resource records on [DNS Kitchen](https://dns.kitchen) through its [API](https://dns.kitchen/api).

Generate an API key on the DNS Kitchen countertop. Pass it as `api_key` or set `DNSKITCHEN_API_KEY`.

## Example Usage

```terraform
terraform {
  required_providers {
    dnskitchen = {
      source = "gmcintire/dnskitchen"
    }
  }
}

# Reads the key from DNSKITCHEN_API_KEY when api_key is not set.
provider "dnskitchen" {
  api_key = var.dnskitchen_api_key
}

variable "dnskitchen_api_key" {
  type      = string
  sensitive = true
}
```

## Schema

### Optional

- `api_key` (String, Sensitive) DNS Kitchen API key. Falls back to `DNSKITCHEN_API_KEY`. The provider fails if neither is set.
- `base_url` (String) API host. Defaults to `https://dns.kitchen`, or `DNSKITCHEN_BASE_URL`.
