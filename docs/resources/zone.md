---
page_title: "dnskitchen_zone Resource - dnskitchen"
description: |-
  A DNS zone on DNS Kitchen.
---

# dnskitchen_zone (Resource)

A DNS zone on DNS Kitchen. A new zone starts with an SOA record and three NS records (`ns1`, `ns2` and `ns3.dns.kitchen.`). Destroying the zone deletes every record in it.

## Example Usage

```terraform
resource "dnskitchen_zone" "example" {
  name = "example.com"
}
```

## Schema

### Required

- `name` (String) The zone name, such as `example.com`. Changing it creates a new zone.

### Read-Only

- `id` (String) The zone name.
- `created` (String) When the zone was created, as reported by DNS Kitchen.
- `updated` (String) When the zone last changed, as reported by DNS Kitchen.
- `record_count` (Number) Number of records in the zone, including SOA and NS.

## Import

```shell
# Import a zone by its name.
terraform import dnskitchen_zone.example example.com
```
