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
