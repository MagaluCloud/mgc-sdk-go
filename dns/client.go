// Package dns provides a client for the Magalu Cloud Managed DNS API.
// This package allows you to manage private DNS domains, resolvable only inside a VPC, and their records.
package dns

import (
	"context"
	"net/http"

	"github.com/MagaluCloud/mgc-sdk-go/client"
	mgc_http "github.com/MagaluCloud/mgc-sdk-go/internal/http"
)

const (
	// DefaultBasePath is the default API base path for DNS operations
	DefaultBasePath = "/dns"
)

// DNSClient represents a client for the Managed DNS service
type DNSClient struct {
	*client.CoreClient
}

// New creates a new DNSClient instance with the provided core client
func New(core *client.CoreClient) *DNSClient {
	if core == nil {
		return nil
	}
	return &DNSClient{CoreClient: core}
}

// newRequest creates a new HTTP request with the DNS API base path
func (c *DNSClient) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	return mgc_http.NewRequest(c.GetConfig(), ctx, method, DefaultBasePath+path, &body)
}

// Domains returns a service for managing private DNS domains
func (c *DNSClient) Domains() DomainService {
	return &domainService{client: c}
}

// Records returns a service for managing the records of a DNS domain
func (c *DNSClient) Records() RecordService {
	return &recordService{client: c}
}
