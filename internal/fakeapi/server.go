// Package fakeapi is an in-memory stand-in for the dns.kitchen API, used by tests.
//
// It follows the request and response shapes in https://dns.kitchen/api. Record IDs
// are a hash of the record values, so changing a record changes its ID, as the real
// API docs describe. Apex names are returned as "@" and TXT data comes back quoted.
// A missing zone returns HTTP 403, as the live API does.
package fakeapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
)

// Record is a resource record as the fake stores it.
type Record struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	TTL   int    `json:"ttl"`
	Class string `json:"class"`
	Type  string `json:"type"`
	Data  string `json:"data"`
}

type zone struct {
	records []Record
}

// Server is a running fake dns.kitchen API.
type Server struct {
	*httptest.Server
	APIKey string

	mu    sync.Mutex
	zones map[string]*zone
}

// New starts a fake server that accepts apiKey as its only valid key.
func New(apiKey string) *Server {
	s := &Server{APIKey: apiKey, zones: map[string]*zone{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

// Records returns a copy of the records in a zone, or nil if the zone is missing.
func (s *Server) Records(zoneName string) []Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	z, ok := s.zones[zoneName]
	if !ok {
		return nil
	}
	return append([]Record(nil), z.records...)
}

// HasZone reports whether the zone exists.
func (s *Server) HasZone(zoneName string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.zones[zoneName]
	return ok
}

// DeleteZone removes a zone, to simulate changes made outside Terraform.
func (s *Server) DeleteZone(zoneName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.zones, zoneName)
}

// DeleteAllOfType removes every record of one type, to simulate changes made outside Terraform.
func (s *Server) DeleteAllOfType(zoneName, recordType string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	z, ok := s.zones[zoneName]
	if !ok {
		return
	}
	kept := z.records[:0]
	for _, rec := range z.records {
		if rec.Type != recordType {
			kept = append(kept, rec)
		}
	}
	z.records = kept
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(w, r) {
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	s.mu.Lock()
	defer s.mu.Unlock()

	switch {
	case len(parts) == 2 && parts[0] == "api" && parts[1] == "zones" && r.Method == http.MethodGet:
		s.listZones(w)
	case len(parts) == 3 && parts[0] == "api" && parts[1] == "zone":
		s.zoneEndpoint(w, r, parts[2])
	case len(parts) == 4 && parts[0] == "api" && parts[1] == "zone" && parts[3] == "records" && r.Method == http.MethodGet:
		s.listRecords(w, parts[2])
	case len(parts) == 4 && parts[0] == "api" && parts[1] == "zone" && parts[3] == "record" && r.Method == http.MethodPost:
		s.createRecord(w, r, parts[2])
	case len(parts) == 5 && parts[0] == "api" && parts[1] == "zone" && parts[3] == "record":
		s.recordEndpoint(w, r, parts[2], parts[4])
	default:
		writeError(w, http.StatusNotFound, "No such endpoint.")
	}
}

func (s *Server) authorized(w http.ResponseWriter, r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		writeError(w, http.StatusUnauthorized, "You must provide an API key for this request.")
		return false
	}
	if auth != "Bearer "+s.APIKey {
		writeError(w, http.StatusForbidden, "The provided API key is not valid.")
		return false
	}
	return true
}

func (s *Server) listZones(w http.ResponseWriter) {
	zones := map[string]any{}
	for name, z := range s.zones {
		zones[name] = map[string]any{"created": 1696724379, "updated": 1767047024, "record_count": len(z.records)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"zones": zones, "zone_count": len(zones)})
}

func (s *Server) zoneEndpoint(w http.ResponseWriter, r *http.Request, name string) {
	z, exists := s.zones[name]
	switch r.Method {
	case http.MethodPost:
		if exists {
			writeError(w, http.StatusConflict, fmt.Sprintf("The %s zone already exists.", name))
			return
		}
		s.zones[name] = newZone()
		writeJSON(w, http.StatusCreated, map[string]any{"result": fmt.Sprintf("The %s zone has been created.", name)})
	case http.MethodGet:
		if !exists {
			writeError(w, http.StatusForbidden, fmt.Sprintf("You do not have permission to manage the %s zone.", name))
			return
		}
		byType := map[string]int{}
		for _, rec := range z.records {
			byType[rec.Type]++
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"zone":                 name,
			"created":              "2025-12-30 02:40:39 UTC",
			"updated":              "2025-12-30 06:57:32 UTC",
			"record_count":         len(z.records),
			"record_count_by_type": byType,
		})
	case http.MethodDelete:
		if !exists {
			writeError(w, http.StatusForbidden, fmt.Sprintf("You do not have permission to manage the %s zone.", name))
			return
		}
		delete(s.zones, name)
		writeJSON(w, http.StatusOK, map[string]any{"zone_id": name, "result": fmt.Sprintf("The %s zone has been deleted.", name)})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

func newZone() *zone {
	z := &zone{}
	z.records = append(z.records, withID(Record{Name: "@", TTL: 3600, Class: "IN", Type: "SOA", Data: "ns1.dns.kitchen. hostmaster.dns.kitchen. 1767130444 3600 900 1209600 300"}))
	for _, ns := range []string{"ns1", "ns2", "ns3"} {
		z.records = append(z.records, withID(Record{Name: "@", TTL: 3600, Class: "IN", Type: "NS", Data: ns + ".dns.kitchen."}))
	}
	return z
}

func (s *Server) listRecords(w http.ResponseWriter, zoneName string) {
	z, ok := s.zones[zoneName]
	if !ok {
		writeError(w, http.StatusForbidden, fmt.Sprintf("You do not have permission to manage the %s zone.", zoneName))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"zone": zoneName, "records": z.records, "record_count": len(z.records)})
}

func (s *Server) createRecord(w http.ResponseWriter, r *http.Request, zoneName string) {
	z, ok := s.zones[zoneName]
	if !ok {
		writeError(w, http.StatusForbidden, fmt.Sprintf("You do not have permission to manage the %s zone.", zoneName))
		return
	}
	var in Record
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "The request body is not valid JSON.")
		return
	}
	if in.Type == "" || in.Data == "" {
		writeError(w, http.StatusBadRequest, "A record needs a type and data.")
		return
	}
	rec := withID(canonical(in, zoneName))
	if z.index(rec.ID) >= 0 {
		writeError(w, http.StatusConflict, "This resource record already exists.")
		return
	}
	z.records = append(z.records, rec)
	writeJSON(w, http.StatusCreated, map[string]any{"record_id": rec.ID, "result": "The DNS resource record has been created."})
}

func (s *Server) recordEndpoint(w http.ResponseWriter, r *http.Request, zoneName, id string) {
	z, ok := s.zones[zoneName]
	if !ok {
		writeError(w, http.StatusForbidden, fmt.Sprintf("You do not have permission to manage the %s zone.", zoneName))
		return
	}
	i := z.index(id)
	if i < 0 {
		writeError(w, http.StatusNotFound, "The resource record was not found.")
		return
	}
	switch r.Method {
	case http.MethodPut, http.MethodPatch:
		var patch map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
			writeError(w, http.StatusBadRequest, "The request body is not valid JSON.")
			return
		}
		rec := z.records[i]
		merge(&rec, patch)
		rec = withID(canonical(rec, zoneName))
		z.records[i] = rec
		writeJSON(w, http.StatusOK, map[string]any{"record_id": rec.ID, "result": "The resource record has been updated."})
	case http.MethodDelete:
		z.records = append(z.records[:i], z.records[i+1:]...)
		writeJSON(w, http.StatusOK, map[string]any{"record_id": id, "result": "The DNS resource record has been deleted."})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

func merge(rec *Record, patch map[string]json.RawMessage) {
	fields := map[string]any{"name": &rec.Name, "ttl": &rec.TTL, "class": &rec.Class, "type": &rec.Type, "data": &rec.Data}
	keys := make([]string, 0, len(patch))
	for k := range patch {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if dst, ok := fields[k]; ok {
			_ = json.Unmarshal(patch[k], dst)
		}
	}
}

func (z *zone) index(id string) int {
	for i, rec := range z.records {
		if rec.ID == id {
			return i
		}
	}
	return -1
}

// canonical stores apex names as "@" and quotes TXT data, as the real API returns them.
func canonical(rec Record, zoneName string) Record {
	if rec.Name == "" || rec.Name == zoneName+"." {
		rec.Name = "@"
	}
	if rec.Class == "" {
		rec.Class = "IN"
	}
	rec.Type = strings.ToUpper(rec.Type)
	if rec.Type == "TXT" && !strings.HasPrefix(rec.Data, `"`) {
		rec.Data = `"` + rec.Data + `"`
	}
	return rec
}

func withID(rec Record) Record {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%s|%s|%s", rec.Name, rec.TTL, rec.Class, rec.Type, rec.Data)))
	rec.ID = hex.EncodeToString(sum[:8])
	return rec
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, body map[string]any) {
	body["http_response_code"] = status
	body["http_response_text"] = http.StatusText(status)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
