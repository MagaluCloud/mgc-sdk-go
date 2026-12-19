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

// RecordType represents the type of a DNS record.
type RecordType string

const (
	RecordTypeA     RecordType = "A"
	RecordTypeAAAA  RecordType = "AAAA"
	RecordTypeCNAME RecordType = "CNAME"
)

type (
	// Record represents a DNS record of a domain.
	Record struct {
		RecordID  string          `json:"record_id"`
		DomainID  string          `json:"domain_id"`
		Name      string          `json:"name"`
		FQDN      string          `json:"fqdn"`
		Type      RecordType      `json:"type"`
		TTL       int             `json:"ttl"`
		DNSTarget []string        `json:"dns_target"`
		Status    OperationStatus `json:"status"`
		// CreatedAt is an RFC3339 timestamp, or "" while not yet known.
		CreatedAt string `json:"created_at"`
		// UpdatedAt is an RFC3339 timestamp, or "" while not yet known.
		UpdatedAt string `json:"updated_at"`
	}

	// RecordCreateRequest represents the parameters for creating a record in a domain.
	RecordCreateRequest struct {
		Name string     `json:"name"`
		Type RecordType `json:"type"`
		// TTL in seconds; the API assumes 300 when nil.
		TTL       *int     `json:"ttl,omitempty"`
		DNSTarget []string `json:"dns_target"`
	}

	// RecordReplaceRequest represents a full replacement of a record's ttl and values.
	RecordReplaceRequest struct {
		TTL       int      `json:"ttl"`
		DNSTarget []string `json:"dns_target"`
	}

	// RecordOperationResponse represents the response after requesting a record operation.
	RecordOperationResponse struct {
		OperationID string          `json:"operation_id"`
		RecordID    string          `json:"record_id"`
		FQDN        string          `json:"fqdn"`
		Status      OperationStatus `json:"status"`
	}

	// RecordListOptions represents the filters and pagination accepted when listing records.
	RecordListOptions struct {
		Type   RecordType
		Name   string
		Limit  *int
		Offset *int
	}
)

// RecordService defines operations for managing the records of a DNS domain.
type RecordService interface {
	// List retrieves the records of a domain, optionally filtered and paginated.
	List(ctx context.Context, domainID string, opts RecordListOptions) ([]Record, error)
	// Create requests a new record in a domain; it starts as PENDING.
	Create(ctx context.Context, domainID string, req RecordCreateRequest) (*RecordOperationResponse, error)
	// Get retrieves a record by its ID.
	Get(ctx context.Context, domainID, recordID string) (*Record, error)
	// Replace replaces both the ttl and the values of a record.
	Replace(ctx context.Context, domainID, recordID string, req RecordReplaceRequest) (*RecordOperationResponse, error)
	// Delete removes a record from a domain.
	Delete(ctx context.Context, domainID, recordID string) error
}

type recordService struct {
	client *DNSClient
}

func recordsPath(domainID string) string {
	return fmt.Sprintf("%s/%s/records", domainsPath, domainID)
}

func validateRecordIDs(domainID, recordID string) error {
	if domainID == "" {
		return &client.ValidationError{Field: "domain_id", Message: utils.CannotBeEmpty}
	}
	if recordID == "" {
		return &client.ValidationError{Field: "record_id", Message: utils.CannotBeEmpty}
	}
	return nil
}

func (s *recordService) List(ctx context.Context, domainID string, opts RecordListOptions) ([]Record, error) {
	if domainID == "" {
		return nil, &client.ValidationError{Field: "domain_id", Message: utils.CannotBeEmpty}
	}

	query := make(url.Values)
	if opts.Type != "" {
		query.Set("type", string(opts.Type))
	}
	if opts.Name != "" {
		query.Set("name", opts.Name)
	}
	setPagination(query, opts.Limit, opts.Offset)

	result, err := mgc_http.ExecuteSimpleRequestWithRespBody[[]Record](
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodGet,
		recordsPath(domainID),
		nil,
		query,
	)
	if err != nil {
		return nil, err
	}
	return *result, nil
}

func (s *recordService) Create(ctx context.Context, domainID string, req RecordCreateRequest) (*RecordOperationResponse, error) {
	if domainID == "" {
		return nil, &client.ValidationError{Field: "domain_id", Message: utils.CannotBeEmpty}
	}
	if req.Name == "" {
		return nil, &client.ValidationError{Field: "name", Message: utils.CannotBeEmpty}
	}
	if req.Type == "" {
		return nil, &client.ValidationError{Field: "type", Message: utils.CannotBeEmpty}
	}
	if len(req.DNSTarget) == 0 {
		return nil, &client.ValidationError{Field: "dns_target", Message: utils.CannotBeEmpty}
	}

	return mgc_http.ExecuteSimpleRequestWithRespBody[RecordOperationResponse](
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodPost,
		recordsPath(domainID),
		req,
		nil,
	)
}

func (s *recordService) Get(ctx context.Context, domainID, recordID string) (*Record, error) {
	if err := validateRecordIDs(domainID, recordID); err != nil {
		return nil, err
	}

	return mgc_http.ExecuteSimpleRequestWithRespBody[Record](
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodGet,
		fmt.Sprintf("%s/%s", recordsPath(domainID), recordID),
		nil,
		nil,
	)
}

func (s *recordService) Replace(ctx context.Context, domainID, recordID string, req RecordReplaceRequest) (*RecordOperationResponse, error) {
	if err := validateRecordIDs(domainID, recordID); err != nil {
		return nil, err
	}
	if req.TTL == 0 {
		return nil, &client.ValidationError{Field: "ttl", Message: utils.CannotBeEmpty}
	}
	if len(req.DNSTarget) == 0 {
		return nil, &client.ValidationError{Field: "dns_target", Message: utils.CannotBeEmpty}
	}

	return mgc_http.ExecuteSimpleRequestWithRespBody[RecordOperationResponse](
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodPut,
		fmt.Sprintf("%s/%s", recordsPath(domainID), recordID),
		req,
		nil,
	)
}

func (s *recordService) Delete(ctx context.Context, domainID, recordID string) error {
	if err := validateRecordIDs(domainID, recordID); err != nil {
		return err
	}

	return mgc_http.ExecuteSimpleRequest(
		ctx,
		s.client.newRequest,
		s.client.GetConfig(),
		http.MethodDelete,
		fmt.Sprintf("%s/%s", recordsPath(domainID), recordID),
		nil,
		nil,
	)
}
