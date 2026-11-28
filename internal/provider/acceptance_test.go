package provider

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/client"
)

// Acceptance tests run against the real dns.kitchen API. They need TF_ACC=1,
// DNSKITCHEN_API_KEY, and DNSKITCHEN_TEST_ZONE naming an existing zone. They
// create records named tfacc-* plus one apex TXT record, and delete them at the end.
const envTestZone = "DNSKITCHEN_TEST_ZONE"

func accPreCheck(t *testing.T) string {
	t.Helper()
	for _, env := range []string{envAPIKey, envTestZone} {
		if os.Getenv(env) == "" {
			t.Fatalf("%s must be set for acceptance tests", env)
		}
	}
	return os.Getenv(envTestZone)
}

func accRecordsConfig(zone, wwwData string, wwwTTL int) string {
	return fmt.Sprintf(`
provider "dnskitchen" {}

resource "dnskitchen_zone_record" "www" {
  zone_name = %[1]q
  name      = "tfacc-www"
  type      = "A"
  data      = %[2]q
  ttl       = %[3]d
}

resource "dnskitchen_zone_record" "apex_txt" {
  zone_name = %[1]q
  type      = "TXT"
  data      = "tfacc provider test"
  ttl       = 300
}

resource "dnskitchen_zone_record" "mx" {
  zone_name = %[1]q
  name      = "tfacc-mail"
  type      = "MX"
  data      = "10 tfacc-www.%[1]s."
  ttl       = 300
}

resource "dnskitchen_zone_record" "cname" {
  zone_name = %[1]q
  name      = "tfacc-alias"
  type      = "CNAME"
  data      = "tfacc-www.%[1]s."
  ttl       = 300
}

data "dnskitchen_zone_records" "www" {
  zone_name  = %[1]q
  name       = "tfacc-www"
  depends_on = [dnskitchen_zone_record.www]
}
`, zone, wwwData, wwwTTL)
}

func TestAccZoneRecords(t *testing.T) {
	var zone string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { zone = accPreCheck(t) },
		ProtoV6ProviderFactories: testProviderFactories,
		CheckDestroy:             accNoTestRecordsLeft(&zone),
		Steps: []resource.TestStep{
			{
				Config: accRecordsConfig(os.Getenv(envTestZone), "192.0.2.10", 300),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dnskitchen_zone_record.apex_txt", "name", ""),
					resource.TestCheckResourceAttr("dnskitchen_zone_record.apex_txt", "data", "tfacc provider test"),
					resource.TestCheckResourceAttr("data.dnskitchen_zone_records.www", "records.#", "1"),
					resource.TestCheckResourceAttr("data.dnskitchen_zone_records.www", "records.0.data", "192.0.2.10"),
				),
			},
			{
				Config: accRecordsConfig(os.Getenv(envTestZone), "192.0.2.11", 600),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dnskitchen_zone_record.www", "data", "192.0.2.11"),
					resource.TestCheckResourceAttr("dnskitchen_zone_record.www", "ttl", "600"),
					resource.TestCheckResourceAttrSet("dnskitchen_zone_record.www", "id"),
				),
			},
			{
				ResourceName:      "dnskitchen_zone_record.apex_txt",
				ImportState:       true,
				ImportStateIdFunc: importID("dnskitchen_zone_record.apex_txt"),
				ImportStateVerify: true,
			},
			{
				ResourceName:      "dnskitchen_zone_record.mx",
				ImportState:       true,
				ImportStateIdFunc: importID("dnskitchen_zone_record.mx"),
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccZoneDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { accPreCheck(t) },
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "dnskitchen" {}

data "dnskitchen_zone" "test" {
  name = %q
}
`, os.Getenv(envTestZone)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.dnskitchen_zone.test", "record_count_by_type.SOA", "1"),
					resource.TestCheckResourceAttrSet("data.dnskitchen_zone.test", "created"),
				),
			},
		},
	})
}

func accNoTestRecordsLeft(zone *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		c := client.New(client.DefaultBaseURL, os.Getenv(envAPIKey), "terraform-provider-dnskitchen/acctest")
		recs, err := c.ListRecords(context.Background(), *zone)
		if err != nil {
			return err
		}
		for _, r := range recs {
			if strings.HasPrefix(r.Name, "tfacc-") || strings.Contains(r.Data, "tfacc") {
				return fmt.Errorf("test record left behind: %+v", r)
			}
		}
		return nil
	}
}

// TestAccZone creates and destroys a throwaway zone. It takes one zone slot on the
// account while it runs, so it also needs DNSKITCHEN_TEST_CREATE_ZONE=1.
func TestAccZone(t *testing.T) {
	if os.Getenv("DNSKITCHEN_TEST_CREATE_ZONE") != "1" {
		t.Skip("set DNSKITCHEN_TEST_CREATE_ZONE=1 to create and delete a real zone")
	}
	zone := "tfacc-" + acctest.RandString(8) + ".invalid"
	c := client.New(client.DefaultBaseURL, os.Getenv(envAPIKey), "terraform-provider-dnskitchen/acctest")
	config := fmt.Sprintf(`
provider "dnskitchen" {}

resource "dnskitchen_zone" "test" {
  name = %q
}

resource "dnskitchen_zone_record" "www" {
  zone_name = dnskitchen_zone.test.name
  name      = "www"
  type      = "A"
  data      = "192.0.2.10"
}
`, zone)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { accPreCheck(t) },
		ProtoV6ProviderFactories: testProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			ctx := context.Background()
			_, err := c.GetZone(ctx, zone)
			if err != nil && c.ZoneMissing(ctx, zone, err) {
				return nil
			}
			return fmt.Errorf("zone %s still exists after destroy (GetZone error: %v)", zone, err)
		},
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dnskitchen_zone.test", "id", zone),
					resource.TestCheckResourceAttrSet("dnskitchen_zone.test", "created"),
					resource.TestCheckResourceAttr("dnskitchen_zone_record.www", "qualified_name", "www."+zone+"."),
				),
			},
			{
				ResourceName:            "dnskitchen_zone.test",
				ImportState:             true,
				ImportStateId:           zone,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"record_count", "updated"},
			},
		},
	})
}
