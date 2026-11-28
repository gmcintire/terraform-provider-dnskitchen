---
page_title: "dnskitchen_zone_records Data Source - dnskitchen"
description: |-
  The resource records in a DNS Kitchen zone.
---

# dnskitchen_zone_records (Data Source)

The resource records in a DNS Kitchen zone, optionally filtered by name and type. The list includes the SOA and NS records DNS Kitchen manages.

## Example Usage

```terraform
data "dnskitchen_zone_records" "nameservers" {
  zone_name = "example.com"
  name      = ""
  type      = "NS"
}

output "nameservers" {
  value = [for r in data.dnskitchen_zone_records.nameservers.records : r.data]
}
```

## Schema

### Required

- `zone_name` (String) The zone to list, such as `example.com`.

### Optional

- `name` (String) Only return records with this name relative to the zone. Use `""` for the apex.
- `type` (String) Only return records of this type, such as `MX`.

### Read-Only

- `id` (String) The zone name.
- `records` (List of Object) The matching records, in the order the API returns them. Each has:
  - `id` (String) The record ID.
  - `name` (String) The name relative to the zone; empty for the apex.
  - `qualified_name` (String) The fully qualified name with a trailing dot.
  - `type` (String) The record type.
  - `ttl` (Number) Time to live in seconds.
  - `data` (String) The record data as DNS Kitchen stores it. TXT data keeps its quotes.
