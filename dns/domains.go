package dns

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/MagaluCloud/mgc-sdk-go/client"
	mgc_http "github.com/MagaluCloud/mgc-sdk-go/internal/http"
	"github.com/MagaluCloud/mgc-sdk-go/internal/utils"
)

type (
	// Domain represents a private DNS domain, resolvable only inside its VPC.
	Domain struct {
		DomainID   string          `json:"domain_id"`
		DomainName string          `json:"domain_name"`
		VpcID      string          `json:"vpc_id"`
		Status     OperationStatus `json:"status"`
		// Nameservers is empty while the domain is PENDING.
		Nameservers []string `json:"nameservers"`
		// CreatedAt is an RFC3339 timestamp, or "" while not yet known.
		CreatedAt string `json:"created_at"`
		// UpdatedAt is an RFC3339 timestamp, or "" while not yet known.
		UpdatedAt string `json:"updated_at"`
	}

	// DomainCreateRequest represents the parameters for creating a private DNS domain.
	DomainCreateRequest struct {
		DomainName string `json:"domain_name"`
		VpcID      string `json:"vpc_id"`
	}

	// DomainOperationResponse represents the response after requesting a domain operation.
	DomainOperationResponse struct {
		OperationID string          `json:"operation_id"`
		DomainID    string          `json:"domain_id"`
		DomainName  string          `json:"domain_name"`
		VpcID       string          `json:"vpc_id"`
		Status      OperationStatus `json:"status"`
	}

	// DomainListOptions represents the filters and pagination accepted when listing domains.
	DomainListOptions struct {
		DomainName string
		VpcID      string
		Limit      *int
		Offset     *int
	}
)

// DomainService defines operations for managing private DNS domains.
type DomainService interface {
	// List retrieves the domains of the current tenant, optionally filtered and paginated.
	List(ctx context.Context, opts DomainListOptions) ([]Domain, error)
	// Create requests a new private domain in a VPC; it starts as PENDING.
	Create(ctx context.Context, req DomainCreateRequest) (*DomainOperationResponse, error)
	// Get retrieves a domain by its ID.
	Get(ctx context.Context, domainID string) (*Domain, error)
	// Delete removes a domain and all its records.
	Delete(ctx context.Context, domainID string) error
}

type domainService struct {
	client *DNSClient
}

func (s *domainService) List(ctx context.Context, opts DomainListOptions) ([]Domain, error) {
	query := make(url.Values)
	if opts.DomainName != "" {
		query.Set("domain_name", opts.DomainName)
	}
	if opts.VpcID != "" {
		query.Set("vpc_id", opts.VpcID)
	}
	setPagination(query, opts.Limit, opts.Offset)

	result, err := mgc_http.ExecuteSimpleRequestWithRespBody[[]Domain](
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodGet,
		domainsPath,
		nil,
		query,
	)
	if err != nil {
		return nil, err
	}
	return *result, nil
}

func (s *domainService) Create(ctx context.Context, req DomainCreateRequest) (*DomainOperationResponse, error) {
	if req.DomainName == "" {
		return nil, &client.ValidationError{Field: "domain_name", Message: utils.CannotBeEmpty}
	}
	if req.VpcID == "" {
		return nil, &client.ValidationError{Field: "vpc_id", Message: utils.CannotBeEmpty}
	}

	return mgc_http.ExecuteSimpleRequestWithRespBody[DomainOperationResponse](
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodPost,
		domainsPath,
		req,
		nil,
	)
}

func (s *domainService) Get(ctx context.Context, domainID string) (*Domain, error) {
	if domainID == "" {
		return nil, &client.ValidationError{Field: "domain_id", Message: utils.CannotBeEmpty}
	}

	return mgc_http.ExecuteSimpleRequestWithRespBody[Domain](
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodGet,
		fmt.Sprintf("%s/%s", domainsPath, domainID),
		nil,
		nil,
	)
}

func (s *domainService) Delete(ctx context.Context, domainID string) error {
	if domainID == "" {
		return &client.ValidationError{Field: "domain_id", Message: utils.CannotBeEmpty}
	}

	return mgc_http.ExecuteSimpleRequest(
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodDelete,
		fmt.Sprintf("%s/%s", domainsPath, domainID),
		nil,
		nil,
	)
}
