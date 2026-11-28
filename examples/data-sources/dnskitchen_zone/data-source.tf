data "dnskitchen_zone" "example" {
  name = "example.com"
}

output "txt_record_count" {
  value = lookup(data.dnskitchen_zone.example.record_count_by_type, "TXT", 0)
}
