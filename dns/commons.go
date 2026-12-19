package dns

import (
	"net/url"
	"strconv"
)

const domainsPath = "/v0/user/managed-dns/domains"

// OperationStatus represents the provisioning status of a domain or a record.
type OperationStatus string

const (
	OperationStatusPending OperationStatus = "PENDING"
	OperationStatusReady   OperationStatus = "READY"
	OperationStatusFailed  OperationStatus = "FAILED"
)

func setPagination(query url.Values, limit, offset *int) {
	if limit != nil {
		query.Set("limit", strconv.Itoa(*limit))
	}
	if offset != nil {
		query.Set("offset", strconv.Itoa(*offset))
	}
}
