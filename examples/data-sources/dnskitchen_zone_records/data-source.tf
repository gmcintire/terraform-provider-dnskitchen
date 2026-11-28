data "dnskitchen_zone_records" "nameservers" {
  zone_name = "example.com"
  name      = ""
  type      = "NS"
}

output "nameservers" {
  value = [for r in data.dnskitchen_zone_records.nameservers.records : r.data]
}
