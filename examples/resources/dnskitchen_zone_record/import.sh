# Import a record as <zone>/<record id>. List record IDs with:
#   curl -H "Authorization: Bearer $DNSKITCHEN_API_KEY" https://dns.kitchen/api/zone/example.com/records
terraform import dnskitchen_zone_record.www example.com/6cc44df4c5d02ea9
