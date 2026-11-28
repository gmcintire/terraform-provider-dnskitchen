---
page_title: "dnskitchen_zone_record Resource - dnskitchen"
description: |-
  A resource record in a DNS Kitchen zone.
---

# dnskitchen_zone_record (Resource)

A resource record in a DNS Kitchen zone.

DNS Kitchen may assign a new `id` when `name`, `type`, `ttl` or `data` changes. The provider stores the ID the API returns, and plans show `id` as known after apply.

## Example Usage

```terraform
resource "dnskitchen_zone_record" "www" {
  zone_name = dnskitchen_zone.example.name
  name      = "www"
  type      = "A"
  data      = "192.0.2.10"
  ttl       = 300
}

# An empty name targets the zone apex.
resource "dnskitchen_zone_record" "mx" {
  zone_name = dnskitchen_zone.example.name
  type      = "MX"
  data      = "10 mail.example.com."
}

resource "dnskitchen_zone_record" "spf" {
  zone_name = dnskitchen_zone.example.name
  type      = "TXT"
  data      = "v=spf1 mx -all"
}
```

## Schema

### Required

- `zone_name` (String) The zone that holds the record, such as `example.com`. Changing it creates a new record.
- `type` (String) The record type in upper case, such as `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `SRV` or `CAA`. `SOA` is read-only and rejected.
- `data` (String) The record data in zone file form, such as `192.0.2.1` or `10 mail.example.com.` for MX. Write hostnames with a trailing dot. TXT data may be written with or without surrounding quotes.

### Optional

- `name` (String) The name relative to the zone, such as `www`. Defaults to `""`, the zone apex. `@` and names ending in `.` are rejected.
- `ttl` (Number) Time to live in seconds. Defaults to `3600`.

### Read-Only

- `id` (String) The record ID. It may change when the record changes.
- `qualified_name` (String) The fully qualified name with a trailing dot, such as `www.example.com.`.

## Import

```shell
# Import a record as <zone>/<record id>. List record IDs with:
#   curl -H "Authorization: Bearer $DNSKITCHEN_API_KEY" https://dns.kitchen/api/zone/example.com/records
terraform import dnskitchen_zone_record.www example.com/6cc44df4c5d02ea9
```
