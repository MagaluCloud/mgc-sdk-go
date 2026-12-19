package dns

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MagaluCloud/mgc-sdk-go/helpers"
)

const wantRecordsPath = "/dns/v0/user/managed-dns/domains/domain-1/records"

func TestRecordService_Create(t *testing.T) {
	tests := []struct {
		name       string
		request    RecordCreateRequest
		response   string
		statusCode int
		want       *RecordOperationResponse
		wantBody   string
		wantErr    bool
	}{
		{
			name: "address record with explicit ttl is requested",
			request: RecordCreateRequest{
				Name:      "www",
				Type:      RecordTypeA,
				TTL:       helpers.IntPtr(600),
				DNSTarget: []string{"203.0.113.10", "203.0.113.11"},
			},
			response: `{
				"operation_id": "op-1",
				"record_id": "record-1",
				"fqdn": "www.backend.acme.corp",
				"status": "PENDING"
			}`,
			statusCode: http.StatusAccepted,
			want: &RecordOperationResponse{
				OperationID: "op-1",
				RecordID:    "record-1",
				FQDN:        "www.backend.acme.corp",
				Status:      OperationStatusPending,
			},
			wantBody: `{"name": "www", "type": "A", "ttl": 600, "dns_target": ["203.0.113.10", "203.0.113.11"]}`,
		},
		{
			name: "ttl is optional",
			request: RecordCreateRequest{
				Name:      "api",
				Type:      RecordTypeCNAME,
				DNSTarget: []string{"www.backend.acme.corp."},
			},
			response:   `{"operation_id": "op-2", "record_id": "record-2", "fqdn": "api.backend.acme.corp", "status": "PENDING"}`,
			statusCode: http.StatusAccepted,
			want: &RecordOperationResponse{
				OperationID: "op-2",
				RecordID:    "record-2",
				FQDN:        "api.backend.acme.corp",
				Status:      OperationStatusPending,
			},
			wantBody: `{"name": "api", "type": "CNAME", "dns_target": ["www.backend.acme.corp."]}`,
		},
		{
			name:       "record type not accepted by the api",
			request:    RecordCreateRequest{Name: "mail", Type: RecordType("MX"), DNSTarget: []string{"10 mx.acme.corp."}},
			response:   `{"error": "unsupported record type"}`,
			statusCode: http.StatusUnprocessableEntity,
			wantErr:    true,
		},
		{
			name:       "invalid response body",
			request:    RecordCreateRequest{Name: "www", Type: RecordTypeA, DNSTarget: []string{"203.0.113.10"}},
			response:   `{invalid json}`,
			statusCode: http.StatusAccepted,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, wantRecordsPath, r.URL.Path)
				assertEqual(t, http.MethodPost, r.Method)
				if tt.wantBody != "" {
					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Errorf("failed to read request body: %v", err)
					}
					assertEqual(t, canonicalJSON(t, tt.wantBody), canonicalJSON(t, string(body)))
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.response))
			}))
			defer server.Close()

			got, err := testDNSClient(server.URL).Records().Create(context.Background(), "domain-1", tt.request)
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
			assertEqual(t, *tt.want, *got)
		})
	}
}

func TestRecordService_CreateValidation(t *testing.T) {
	t.Parallel()

	valid := RecordCreateRequest{Name: "www", Type: RecordTypeA, DNSTarget: []string{"203.0.113.10"}}
	tests := []struct {
		name     string
		domainID string
		mutate   func(r *RecordCreateRequest)
		field    string
	}{
		{name: "domain is required", domainID: "", mutate: func(r *RecordCreateRequest) {}, field: "domain_id"},
		{name: "name is required", domainID: "domain-1", mutate: func(r *RecordCreateRequest) { r.Name = "" }, field: "name"},
		{name: "type is required", domainID: "domain-1", mutate: func(r *RecordCreateRequest) { r.Type = "" }, field: "type"},
		{name: "at least one target is required", domainID: "domain-1", mutate: func(r *RecordCreateRequest) { r.DNSTarget = nil }, field: "dns_target"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := valid
			tt.mutate(&req)
			_, err := testDNSClient("http://localhost").Records().Create(context.Background(), tt.domainID, req)
			assertValidationError(t, err, tt.field)
		})
	}
}

func TestRecordService_Get(t *testing.T) {
	tests := []struct {
		name       string
		response   string
		statusCode int
		wantErr    bool
	}{
		{
			name: "record carries its fqdn and targets",
			response: `{
				"record_id": "record-1",
				"domain_id": "domain-1",
				"name": "www",
				"fqdn": "www.backend.acme.corp",
				"type": "AAAA",
				"ttl": 300,
				"dns_target": ["2001:db8::1"],
				"status": "READY",
				"created_at": "2026-08-31T10:00:00Z",
				"updated_at": ""
			}`,
			statusCode: http.StatusOK,
		},
		{
			name:       "record not found",
			response:   `{"error": "not found"}`,
			statusCode: http.StatusNotFound,
			wantErr:    true,
		},
		{
			name:       "invalid response body",
			response:   `{invalid json}`,
			statusCode: http.StatusOK,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, wantRecordsPath+"/record-1", r.URL.Path)
				assertEqual(t, http.MethodGet, r.Method)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.response))
			}))
			defer server.Close()

			got, err := testDNSClient(server.URL).Records().Get(context.Background(), "domain-1", "record-1")
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
			assertEqual(t, "record-1", got.RecordID)
			assertEqual(t, "domain-1", got.DomainID)
			assertEqual(t, "www", got.Name)
			assertEqual(t, "www.backend.acme.corp", got.FQDN)
			assertEqual(t, RecordTypeAAAA, got.Type)
			assertEqual(t, 300, got.TTL)
			assertEqual(t, 1, len(got.DNSTarget))
			assertEqual(t, "2001:db8::1", got.DNSTarget[0])
			assertEqual(t, OperationStatusReady, got.Status)
			assertEqual(t, "2026-08-31T10:00:00Z", got.CreatedAt)
			assertEqual(t, "", got.UpdatedAt)
		})
	}
}

func TestRecordService_GetValidation(t *testing.T) {
	t.Parallel()

	_, err := testDNSClient("http://localhost").Records().Get(context.Background(), "", "record-1")
	assertValidationError(t, err, "domain_id")

	_, err = testDNSClient("http://localhost").Records().Get(context.Background(), "domain-1", "")
	assertValidationError(t, err, "record_id")
}

func TestRecordService_List(t *testing.T) {
	tests := []struct {
		name       string
		opts       RecordListOptions
		wantQuery  string
		response   string
		statusCode int
		wantLen    int
		wantErr    bool
	}{
		{
			name:       "without filters sends no query",
			response:   `[{"record_id": "record-1"}, {"record_id": "record-2"}]`,
			statusCode: http.StatusOK,
			wantLen:    2,
		},
		{
			name: "filters by type and name with pagination",
			opts: RecordListOptions{
				Type:   RecordTypeA,
				Name:   "www",
				Limit:  helpers.IntPtr(50),
				Offset: helpers.IntPtr(0),
			},
			wantQuery:  "limit=50&name=www&offset=0&type=A",
			response:   `[]`,
			statusCode: http.StatusOK,
			wantLen:    0,
		},
		{
			name:       "domain not found",
			response:   `{"error": "not found"}`,
			statusCode: http.StatusNotFound,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, wantRecordsPath, r.URL.Path)
				assertEqual(t, http.MethodGet, r.Method)
				assertEqual(t, tt.wantQuery, r.URL.Query().Encode())
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.response))
			}))
			defer server.Close()

			got, err := testDNSClient(server.URL).Records().List(context.Background(), "domain-1", tt.opts)
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
			assertEqual(t, tt.wantLen, len(got))
		})
	}
}

func TestRecordService_ListValidation(t *testing.T) {
	t.Parallel()
	_, err := testDNSClient("http://localhost").Records().List(context.Background(), "", RecordListOptions{})
	assertValidationError(t, err, "domain_id")
}

func TestRecordService_Replace(t *testing.T) {
	tests := []struct {
		name       string
		request    RecordReplaceRequest
		response   string
		statusCode int
		want       *RecordOperationResponse
		wantBody   string
		wantErr    bool
	}{
		{
			name:    "ttl and targets are replaced together",
			request: RecordReplaceRequest{TTL: 300, DNSTarget: []string{"203.0.113.20"}},
			response: `{
				"operation_id": "op-3",
				"record_id": "record-1",
				"fqdn": "www.backend.acme.corp",
				"status": "PENDING"
			}`,
			statusCode: http.StatusOK,
			want: &RecordOperationResponse{
				OperationID: "op-3",
				RecordID:    "record-1",
				FQDN:        "www.backend.acme.corp",
				Status:      OperationStatusPending,
			},
			wantBody: `{"ttl": 300, "dns_target": ["203.0.113.20"]}`,
		},
		{
			name:       "record not found",
			request:    RecordReplaceRequest{TTL: 300, DNSTarget: []string{"203.0.113.20"}},
			response:   `{"error": "not found"}`,
			statusCode: http.StatusNotFound,
			wantErr:    true,
		},
		{
			name:       "invalid response body",
			request:    RecordReplaceRequest{TTL: 300, DNSTarget: []string{"203.0.113.20"}},
			response:   `{invalid json}`,
			statusCode: http.StatusOK,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, wantRecordsPath+"/record-1", r.URL.Path)
				assertEqual(t, http.MethodPut, r.Method)
				if tt.wantBody != "" {
					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Errorf("failed to read request body: %v", err)
					}
					assertEqual(t, canonicalJSON(t, tt.wantBody), canonicalJSON(t, string(body)))
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.response))
			}))
			defer server.Close()

			got, err := testDNSClient(server.URL).Records().Replace(context.Background(), "domain-1", "record-1", tt.request)
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
			assertEqual(t, *tt.want, *got)
		})
	}
}

func TestRecordService_ReplaceValidation(t *testing.T) {
	t.Parallel()

	valid := RecordReplaceRequest{TTL: 300, DNSTarget: []string{"203.0.113.20"}}
	tests := []struct {
		name     string
		domainID string
		recordID string
		request  RecordReplaceRequest
		field    string
	}{
		{name: "domain is required", recordID: "record-1", request: valid, field: "domain_id"},
		{name: "record is required", domainID: "domain-1", request: valid, field: "record_id"},
		{name: "ttl is required", domainID: "domain-1", recordID: "record-1", request: RecordReplaceRequest{DNSTarget: []string{"203.0.113.20"}}, field: "ttl"},
		{name: "at least one target is required", domainID: "domain-1", recordID: "record-1", request: RecordReplaceRequest{TTL: 300}, field: "dns_target"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := testDNSClient("http://localhost").Records().Replace(context.Background(), tt.domainID, tt.recordID, tt.request)
			assertValidationError(t, err, tt.field)
		})
	}
}

func TestRecordService_Delete(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    bool
	}{
		{name: "record is removed", statusCode: http.StatusNoContent},
		{name: "record not found", statusCode: http.StatusNotFound, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, wantRecordsPath+"/record-1", r.URL.Path)
				assertEqual(t, http.MethodDelete, r.Method)
				w.WriteHeader(tt.statusCode)
			}))
			defer server.Close()

			err := testDNSClient(server.URL).Records().Delete(context.Background(), "domain-1", "record-1")
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
		})
	}
}

func TestRecordService_DeleteValidation(t *testing.T) {
	t.Parallel()

	err := testDNSClient("http://localhost").Records().Delete(context.Background(), "", "record-1")
	assertValidationError(t, err, "domain_id")

	err = testDNSClient("http://localhost").Records().Delete(context.Background(), "domain-1", "")
	assertValidationError(t, err, "record_id")
}
