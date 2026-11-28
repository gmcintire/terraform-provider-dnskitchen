package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/fakeapi"
)

const testAPIKey = "test-key"

var testProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"dnskitchen": providerserver.NewProtocol6WithError(New("test")()),
}

// newFake starts a fake dns.kitchen API for one test.
func newFake(t *testing.T) *fakeapi.Server {
	t.Helper()
	srv := fakeapi.New(testAPIKey)
	t.Cleanup(srv.Close)
	return srv
}

// providerConfig points the provider at the fake API.
func providerConfig(srv *fakeapi.Server) string {
	return fmt.Sprintf(`
provider "dnskitchen" {
  api_key  = %q
  base_url = %q
}
`, srv.APIKey, srv.URL)
}
