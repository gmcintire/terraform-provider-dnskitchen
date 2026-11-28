---
page_title: "dnskitchen_zone Data Source - dnskitchen"
description: |-
  Information about an existing DNS Kitchen zone.
---

# dnskitchen_zone (Data Source)

Information about an existing DNS Kitchen zone.

## Example Usage

```terraform
data "dnskitchen_zone" "example" {
  name = "example.com"
}

output "txt_record_count" {
  value = lookup(data.dnskitchen_zone.example.record_count_by_type, "TXT", 0)
}
```

## Schema

### Required

- `name` (String) The zone name, such as `example.com`.

### Read-Only

- `id` (String) The zone name.
- `created` (String) When the zone was created.
- `updated` (String) When the zone last changed.
- `record_count` (Number) Number of records in the zone, including SOA and NS.
- `record_count_by_type` (Map of Number) Number of records per record type, such as `{ NS = 3, TXT = 2 }`.
