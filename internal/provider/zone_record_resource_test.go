package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/fakeapi"
)

func recordConfig(srv *fakeapi.Server, name, data string, ttl int) string {
	return providerConfig(srv) + fmt.Sprintf(`
resource "dnskitchen_zone" "test" {
  name = "example.com"
}

resource "dnskitchen_zone_record" "test" {
  zone_name = dnskitchen_zone.test.name
  name      = %q
  type      = "A"
  data      = %q
  ttl       = %d
}
`, name, data, ttl)
}

func TestZoneRecordCreateUpdateImport(t *testing.T) {
	srv := newFake(t)
	var firstID string
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: recordConfig(srv, "www", "127.0.0.1", 300),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dnskitchen_zone_record.test", "qualified_name", "www.example.com."),
					resource.TestCheckResourceAttr("dnskitchen_zone_record.test", "data", "127.0.0.1"),
					saveAttr("dnskitchen_zone_record.test", "id", &firstID),
					recordExists(srv, "A", "127.0.0.1", 300),
				),
			},
			{
				Config: recordConfig(srv, "www", "127.0.0.2", 600),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dnskitchen_zone_record.test", "data", "127.0.0.2"),
					resource.TestCheckResourceAttr("dnskitchen_zone_record.test", "ttl", "600"),
					attrChanged("dnskitchen_zone_record.test", "id", &firstID),
					recordExists(srv, "A", "127.0.0.2", 600),
				),
			},
			{
				ResourceName:      "dnskitchen_zone_record.test",
				ImportState:       true,
				ImportStateIdFunc: importID("dnskitchen_zone_record.test"),
				ImportStateVerify: true,
			},
		},
	})
}

func TestZoneRecordApexTXTHasNoDiffAfterApply(t *testing.T) {
	srv := newFake(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig(srv) + `
resource "dnskitchen_zone" "test" {
  name = "example.com"
}

resource "dnskitchen_zone_record" "spf" {
  zone_name = dnskitchen_zone.test.name
  type      = "TXT"
  data      = "v=spf1 -all"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dnskitchen_zone_record.spf", "name", ""),
					resource.TestCheckResourceAttr("dnskitchen_zone_record.spf", "qualified_name", "example.com."),
					resource.TestCheckResourceAttr("dnskitchen_zone_record.spf", "ttl", "3600"),
					resource.TestCheckResourceAttr("dnskitchen_zone_record.spf", "data", "v=spf1 -all"),
				),
			},
		},
	})
}

func TestZoneRecordDeletedOutsideTerraformIsRecreated(t *testing.T) {
	srv := newFake(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: recordConfig(srv, "www", "127.0.0.1", 300)},
			{
				PreConfig: func() { srv.DeleteAllOfType("example.com", "A") },
				Config:    recordConfig(srv, "www", "127.0.0.1", 300),
				Check:     recordExists(srv, "A", "127.0.0.1", 300),
			},
		},
	})
}

func TestZoneRecordsDataSourceFiltersByType(t *testing.T) {
	srv := newFake(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: recordConfig(srv, "www", "127.0.0.1", 300) + `
data "dnskitchen_zone_records" "ns" {
  zone_name = dnskitchen_zone.test.name
  type      = "NS"
  depends_on = [dnskitchen_zone_record.test]
}

data "dnskitchen_zone_records" "www" {
  zone_name  = dnskitchen_zone.test.name
  name       = "www"
  depends_on = [dnskitchen_zone_record.test]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.dnskitchen_zone_records.ns", "records.#", "3"),
					resource.TestCheckResourceAttr("data.dnskitchen_zone_records.ns", "records.0.name", ""),
					resource.TestCheckResourceAttr("data.dnskitchen_zone_records.www", "records.#", "1"),
					resource.TestCheckResourceAttr("data.dnskitchen_zone_records.www", "records.0.data", "127.0.0.1"),
				),
			},
		},
	})
}

func recordExists(srv *fakeapi.Server, typ, data string, ttl int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		for _, r := range srv.Records("example.com") {
			if r.Type == typ && r.Data == data && r.TTL == ttl {
				return nil
			}
		}
		return fmt.Errorf("no %s record %s with TTL %d in fake API: %+v", typ, data, ttl, srv.Records("example.com"))
	}
}

func saveAttr(name, attr string, dst *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("%s not in state", name)
		}
		*dst = rs.Primary.Attributes[attr]
		return nil
	}
}

func attrChanged(name, attr string, old *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		var now string
		if err := saveAttr(name, attr, &now)(s); err != nil {
			return err
		}
		if now == *old {
			return fmt.Errorf("%s.%s stayed %q, want a new value", name, attr, now)
		}
		return nil
	}
}

func importID(name string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return "", fmt.Errorf("%s not in state", name)
		}
		return rs.Primary.Attributes["zone_name"] + "/" + rs.Primary.ID, nil
	}
}
