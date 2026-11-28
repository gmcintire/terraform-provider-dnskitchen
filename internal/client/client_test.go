package client_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gmcintire/terraform-provider-dnskitchen/internal/client"
	"github.com/gmcintire/terraform-provider-dnskitchen/internal/fakeapi"
)

const testKey = "test-key"

func setup(t *testing.T) (*fakeapi.Server, *client.Client) {
	t.Helper()
	srv := fakeapi.New(testKey)
	t.Cleanup(srv.Close)
	return srv, client.New(srv.URL, testKey, "test")
}

func TestCreateZoneThenGetZoneReturnsDefaultRecordCount(t *testing.T) {
	_, c := setup(t)
	ctx := context.Background()
	if err := c.CreateZone(ctx, "example.com"); err != nil {
		t.Fatalf("CreateZone: %v", err)
	}
	z, err := c.GetZone(ctx, "example.com")
	if err != nil {
		t.Fatalf("GetZone: %v", err)
	}
	if z.Name != "example.com" || z.RecordCount != 4 {
		t.Fatalf("got zone %+v, want example.com with 4 records", z)
	}
}

func TestGetMissingZoneReturnsZoneMissing(t *testing.T) {
	_, c := setup(t)
	ctx := context.Background()
	_, err := c.GetZone(ctx, "missing.com")
	if !c.ZoneMissing(ctx, "missing.com", err) {
		t.Fatalf("got %v, want zone missing", err)
	}
}

func TestWrongKeyIsNotZoneMissing(t *testing.T) {
	srv, _ := setup(t)
	c := client.New(srv.URL, "wrong", "test")
	ctx := context.Background()
	_, err := c.GetZone(ctx, "example.com")
	if c.ZoneMissing(ctx, "example.com", err) {
		t.Fatalf("a bad API key must not look like a missing zone: %v", err)
	}
}

func TestDeleteZoneRemovesIt(t *testing.T) {
	srv, c := setup(t)
	ctx := context.Background()
	mustCreateZone(t, c, "example.com")
	if err := c.DeleteZone(ctx, "example.com"); err != nil {
		t.Fatalf("DeleteZone: %v", err)
	}
	if srv.HasZone("example.com") {
		t.Fatal("zone still exists after DeleteZone")
	}
}

func TestListZonesReturnsSortedNames(t *testing.T) {
	_, c := setup(t)
	mustCreateZone(t, c, "b.com")
	mustCreateZone(t, c, "a.com")
	names, err := c.ListZones(context.Background())
	if err != nil {
		t.Fatalf("ListZones: %v", err)
	}
	if len(names) != 2 || names[0] != "a.com" || names[1] != "b.com" {
		t.Fatalf("got %v, want [a.com b.com]", names)
	}
}

func TestWrongKeyReturnsAPIErrorMessage(t *testing.T) {
	srv, _ := setup(t)
	c := client.New(srv.URL, "wrong", "test")
	_, err := c.GetZone(context.Background(), "example.com")
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 403 || apiErr.Message != "The provided API key is not valid." {
		t.Fatalf("got %v, want 403 APIError with message", err)
	}
}

func TestCreateRecordAppearsInListRecords(t *testing.T) {
	_, c := setup(t)
	ctx := context.Background()
	mustCreateZone(t, c, "example.com")
	id, err := c.CreateRecord(ctx, "example.com", client.RecordInput{Name: "www.example.com.", TTL: 300, Type: "A", Data: "127.0.0.1"})
	if err != nil {
		t.Fatalf("CreateRecord: %v", err)
	}
	recs, err := c.ListRecords(ctx, "example.com")
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	got, ok := client.FindRecord(recs, id)
	if !ok || got.Data != "127.0.0.1" || got.TTL != 300 || got.Type != "A" {
		t.Fatalf("record %s not listed correctly: %+v", id, recs)
	}
}

func TestUpdateRecordReturnsNewID(t *testing.T) {
	_, c := setup(t)
	ctx := context.Background()
	mustCreateZone(t, c, "example.com")
	id, err := c.CreateRecord(ctx, "example.com", client.RecordInput{Name: "www.example.com.", TTL: 300, Type: "A", Data: "127.0.0.1"})
	if err != nil {
		t.Fatalf("CreateRecord: %v", err)
	}
	newID, err := c.UpdateRecord(ctx, "example.com", id, client.RecordInput{Name: "www.example.com.", TTL: 600, Type: "A", Data: "127.0.0.2"})
	if err != nil {
		t.Fatalf("UpdateRecord: %v", err)
	}
	if newID == "" || newID == id {
		t.Fatalf("got new ID %q, want a different non-empty ID than %q", newID, id)
	}
}

func TestDeleteRecordRemovesIt(t *testing.T) {
	srv, c := setup(t)
	ctx := context.Background()
	mustCreateZone(t, c, "example.com")
	id, err := c.CreateRecord(ctx, "example.com", client.RecordInput{Name: "www.example.com.", TTL: 300, Type: "A", Data: "127.0.0.1"})
	if err != nil {
		t.Fatalf("CreateRecord: %v", err)
	}
	if err := c.DeleteRecord(ctx, "example.com", id); err != nil {
		t.Fatalf("DeleteRecord: %v", err)
	}
	if len(srv.Records("example.com")) != 4 {
		t.Fatalf("got %d records, want the 4 defaults", len(srv.Records("example.com")))
	}
}

func mustCreateZone(t *testing.T, c *client.Client, name string) {
	t.Helper()
	if err := c.CreateZone(context.Background(), name); err != nil {
		t.Fatalf("CreateZone(%s): %v", name, err)
	}
}
