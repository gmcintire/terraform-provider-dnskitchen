package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestZoneResourceCreateImportDestroy(t *testing.T) {
	srv := newFake(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			if srv.HasZone("example.com") {
				return fmt.Errorf("zone example.com still exists")
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: providerConfig(srv) + `
resource "dnskitchen_zone" "test" {
  name = "example.com"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dnskitchen_zone.test", "id", "example.com"),
					resource.TestCheckResourceAttr("dnskitchen_zone.test", "record_count", "4"),
					func(*terraform.State) error {
						if !srv.HasZone("example.com") {
							return fmt.Errorf("zone example.com was not created")
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "dnskitchen_zone.test",
				ImportState:       true,
				ImportStateId:     "example.com",
				ImportStateVerify: true,
			},
		},
	})
}

func TestZoneDataSourceReadsRecordCounts(t *testing.T) {
	srv := newFake(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig(srv) + `
resource "dnskitchen_zone" "test" {
  name = "example.com"
}

data "dnskitchen_zone" "test" {
  name = dnskitchen_zone.test.name
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.dnskitchen_zone.test", "record_count", "4"),
					resource.TestCheckResourceAttr("data.dnskitchen_zone.test", "record_count_by_type.NS", "3"),
				),
			},
		},
	})
}

func TestProviderRejectsWrongAPIKey(t *testing.T) {
	srv := newFake(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "dnskitchen" {
  api_key  = "wrong"
  base_url = %q
}

data "dnskitchen_zone" "test" {
  name = "example.com"
}
`, srv.URL),
				ExpectError: regexp.MustCompile(`The provided API key is not valid`),
			},
		},
	})
}

func TestZoneDeletedOutsideTerraformIsRecreated(t *testing.T) {
	srv := newFake(t)
	config := providerConfig(srv) + `
resource "dnskitchen_zone" "test" {
  name = "example.com"
}

resource "dnskitchen_zone_record" "www" {
  zone_name = dnskitchen_zone.test.name
  name      = "www"
  type      = "A"
  data      = "192.0.2.10"
}
`
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() { srv.DeleteZone("example.com") },
				Config:    config,
				Check: func(*terraform.State) error {
					if len(srv.Records("example.com")) != 5 {
						return fmt.Errorf("want zone recreated with 4 defaults plus www, got %+v", srv.Records("example.com"))
					}
					return nil
				},
			},
		},
	})
}
