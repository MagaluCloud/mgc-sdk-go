package dns

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MagaluCloud/mgc-sdk-go/helpers"
)

const wantDomainsPath = "/dns/v0/user/managed-dns/domains"

func TestDomainService_Create(t *testing.T) {
	tests := []struct {
		name       string
		request    DomainCreateRequest
		response   string
		statusCode int
		want       *DomainOperationResponse
		wantBody   string
		wantErr    bool
	}{
		{
			name:    "private domain in a vpc is requested",
			request: DomainCreateRequest{DomainName: "backend.acme.corp", VpcID: "vpc-1"},
			response: `{
				"operation_id": "op-1",
				"domain_id": "domain-1",
				"domain_name": "backend.acme.corp",
				"vpc_id": "vpc-1",
				"status": "PENDING"
			}`,
			statusCode: http.StatusAccepted,
			want: &DomainOperationResponse{
				OperationID: "op-1",
				DomainID:    "domain-1",
				DomainName:  "backend.acme.corp",
				VpcID:       "vpc-1",
				Status:      OperationStatusPending,
			},
			wantBody: `{"domain_name": "backend.acme.corp", "vpc_id": "vpc-1"}`,
		},
		{
			name:       "domain already exists in the vpc",
			request:    DomainCreateRequest{DomainName: "backend.acme.corp", VpcID: "vpc-1"},
			response:   `{"error": "domain already exists"}`,
			statusCode: http.StatusConflict,
			wantErr:    true,
		},
		{
			name:       "invalid response body",
			request:    DomainCreateRequest{DomainName: "backend.acme.corp", VpcID: "vpc-1"},
			response:   `{invalid json}`,
			statusCode: http.StatusAccepted,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, wantDomainsPath, r.URL.Path)
				assertEqual(t, http.MethodPost, r.Method)
				assertEqual(t, "", r.Header.Get("x-tenant-id"))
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

			got, err := testDNSClient(server.URL).Domains().Create(context.Background(), tt.request)
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
			assertEqual(t, *tt.want, *got)
		})
	}
}

func TestDomainService_CreateValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		request DomainCreateRequest
		field   string
	}{
		{name: "domain name is required", request: DomainCreateRequest{VpcID: "vpc-1"}, field: "domain_name"},
		{name: "vpc is required", request: DomainCreateRequest{DomainName: "backend.acme.corp"}, field: "vpc_id"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := testDNSClient("http://localhost").Domains().Create(context.Background(), tt.request)
			assertValidationError(t, err, tt.field)
		})
	}
}

func TestDomainService_Get(t *testing.T) {
	tests := []struct {
		name       string
		response   string
		statusCode int
		wantErr    bool
	}{
		{
			name: "ready domain has nameservers",
			response: `{
				"domain_id": "domain-1",
				"domain_name": "backend.acme.corp",
				"vpc_id": "vpc-1",
				"status": "READY",
				"nameservers": ["ns1.mgc.internal", "ns2.mgc.internal"],
				"created_at": "2026-08-31T10:00:00Z",
				"updated_at": "2026-08-31T10:05:00Z"
			}`,
			statusCode: http.StatusOK,
		},
		{
			name:       "domain not found",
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
				assertEqual(t, wantDomainsPath+"/domain-1", r.URL.Path)
				assertEqual(t, http.MethodGet, r.Method)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.response))
			}))
			defer server.Close()

			got, err := testDNSClient(server.URL).Domains().Get(context.Background(), "domain-1")
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
			assertEqual(t, "domain-1", got.DomainID)
			assertEqual(t, "backend.acme.corp", got.DomainName)
			assertEqual(t, "vpc-1", got.VpcID)
			assertEqual(t, OperationStatusReady, got.Status)
			assertEqual(t, 2, len(got.Nameservers))
			assertEqual(t, "ns1.mgc.internal", got.Nameservers[0])
			assertEqual(t, "2026-08-31T10:00:00Z", got.CreatedAt)
			assertEqual(t, "2026-08-31T10:05:00Z", got.UpdatedAt)
		})
	}
}

func TestDomainService_GetValidation(t *testing.T) {
	t.Parallel()
	_, err := testDNSClient("http://localhost").Domains().Get(context.Background(), "")
	assertValidationError(t, err, "domain_id")
}

func TestDomainService_List(t *testing.T) {
	tests := []struct {
		name       string
		opts       DomainListOptions
		wantQuery  string
		response   string
		statusCode int
		wantLen    int
		wantErr    bool
	}{
		{
			name:       "without filters sends no query",
			response:   `[{"domain_id": "domain-1", "status": "READY"}, {"domain_id": "domain-2", "status": "PENDING"}]`,
			statusCode: http.StatusOK,
			wantLen:    2,
		},
		{
			name: "filters by name and vpc with pagination",
			opts: DomainListOptions{
				DomainName: "backend.acme.corp",
				VpcID:      "vpc-1",
				Limit:      helpers.IntPtr(10),
				Offset:     helpers.IntPtr(20),
			},
			wantQuery:  "domain_name=backend.acme.corp&limit=10&offset=20&vpc_id=vpc-1",
			response:   `[]`,
			statusCode: http.StatusOK,
			wantLen:    0,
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
				assertEqual(t, wantDomainsPath, r.URL.Path)
				assertEqual(t, http.MethodGet, r.Method)
				assertEqual(t, tt.wantQuery, r.URL.Query().Encode())
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.response))
			}))
			defer server.Close()

			got, err := testDNSClient(server.URL).Domains().List(context.Background(), tt.opts)
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
			assertEqual(t, tt.wantLen, len(got))
		})
	}
}

func TestDomainService_Delete(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    bool
	}{
		{name: "domain and its records are removed", statusCode: http.StatusNoContent},
		{name: "domain not found", statusCode: http.StatusNotFound, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assertEqual(t, wantDomainsPath+"/domain-1", r.URL.Path)
				assertEqual(t, http.MethodDelete, r.Method)
				w.WriteHeader(tt.statusCode)
			}))
			defer server.Close()

			err := testDNSClient(server.URL).Domains().Delete(context.Background(), "domain-1")
			if tt.wantErr {
				assertError(t, err)
				return
			}
			assertNoError(t, err)
		})
	}
}

func TestDomainService_DeleteValidation(t *testing.T) {
	t.Parallel()
	err := testDNSClient("http://localhost").Domains().Delete(context.Background(), "")
	assertValidationError(t, err, "domain_id")
}
