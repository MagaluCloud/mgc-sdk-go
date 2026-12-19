package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/MagaluCloud/mgc-sdk-go/client"
	"github.com/MagaluCloud/mgc-sdk-go/dns"
	"github.com/MagaluCloud/mgc-sdk-go/helpers"
)

func main() {
	// A private domain belongs to a VPC: set MGC_VPC_ID to the ID of one you already own.
	vpcID := os.Getenv("MGC_VPC_ID")
	if vpcID == "" {
		log.Fatal("MGC_VPC_ID environment variable is not set")
	}

	ExampleListDomains()
	domainID := ExampleCreateDomain(vpcID)
	ExampleGetDomain(domainID)

	recordID := ExampleCreateRecord(domainID)
	ExampleListRecords(domainID)
	ExampleGetRecord(domainID, recordID)
	ExampleReplaceRecord(domainID, recordID)

	// Cleanup: deleting the domain also removes its records.
	ExampleDeleteRecord(domainID, recordID)
	ExampleDeleteDomain(domainID)
}

// newDNSClient builds a DNS client for br-se1 from the MGC_API_TOKEN environment variable.
func newDNSClient() *dns.DNSClient {
	apiToken := os.Getenv("MGC_API_TOKEN")
	if apiToken == "" {
		log.Fatal("MGC_API_TOKEN environment variable is not set")
	}

	core := client.NewMgcClient(client.WithJWToken(apiToken), client.WithBaseURL(client.BrSe1))
	return dns.New(core)
}

func ExampleListDomains() {
	domains, err := newDNSClient().Domains().List(context.Background(), dns.DomainListOptions{Limit: helpers.IntPtr(10)})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d domains\n", len(domains))
	for _, d := range domains {
		fmt.Printf("  %s %s (%s)\n", d.DomainID, d.DomainName, d.Status)
	}
}

func ExampleCreateDomain(vpcID string) string {
	ctx := context.Background()
	domains := newDNSClient().Domains()

	resp, err := domains.Create(ctx, dns.DomainCreateRequest{
		DomainName: fmt.Sprintf("example-%d.acme.corp", time.Now().Unix()),
		VpcID:      vpcID,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Requested domain %s (%s)\n", resp.DomainID, resp.Status)

	waitDomainReady(ctx, domains, resp.DomainID)
	return resp.DomainID
}

func ExampleGetDomain(domainID string) {
	domain, err := newDNSClient().Domains().Get(context.Background(), domainID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Domain %s is %s, nameservers %v\n", domain.DomainName, domain.Status, domain.Nameservers)
}

func ExampleDeleteDomain(domainID string) {
	if err := newDNSClient().Domains().Delete(context.Background(), domainID); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Deleted domain %s\n", domainID)
}

func ExampleCreateRecord(domainID string) string {
	ctx := context.Background()
	records := newDNSClient().Records()

	resp, err := records.Create(ctx, domainID, dns.RecordCreateRequest{
		Name:      "www",
		Type:      dns.RecordTypeA,
		TTL:       helpers.IntPtr(300),
		DNSTarget: []string{"203.0.113.10"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Requested record %s (%s)\n", resp.FQDN, resp.Status)

	waitRecordReady(ctx, records, domainID, resp.RecordID)
	return resp.RecordID
}

func ExampleListRecords(domainID string) {
	records, err := newDNSClient().Records().List(context.Background(), domainID, dns.RecordListOptions{Type: dns.RecordTypeA})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d A records\n", len(records))
	for _, r := range records {
		fmt.Printf("  %s %s ttl=%d %v\n", r.FQDN, r.Type, r.TTL, r.DNSTarget)
	}
}

func ExampleGetRecord(domainID, recordID string) {
	record, err := newDNSClient().Records().Get(context.Background(), domainID, recordID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Record %s is %s: %v\n", record.FQDN, record.Status, record.DNSTarget)
}

func ExampleReplaceRecord(domainID, recordID string) {
	ctx := context.Background()
	records := newDNSClient().Records()

	resp, err := records.Replace(ctx, domainID, recordID, dns.RecordReplaceRequest{
		TTL:       600,
		DNSTarget: []string{"203.0.113.20", "203.0.113.21"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Requested replacement of %s (%s)\n", resp.FQDN, resp.Status)

	waitRecordReady(ctx, records, domainID, recordID)
}

func ExampleDeleteRecord(domainID, recordID string) {
	if err := newDNSClient().Records().Delete(context.Background(), domainID, recordID); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Deleted record %s\n", recordID)
}

func waitDomainReady(ctx context.Context, domains dns.DomainService, domainID string) {
	for range 60 {
		domain, err := domains.Get(ctx, domainID)
		if err != nil {
			log.Fatal(err)
		}
		switch domain.Status {
		case dns.OperationStatusReady:
			return
		case dns.OperationStatusFailed:
			log.Fatalf("domain %s failed", domainID)
		}
		time.Sleep(5 * time.Second)
	}
	log.Fatalf("timeout waiting for domain %s", domainID)
}

func waitRecordReady(ctx context.Context, records dns.RecordService, domainID, recordID string) {
	for range 60 {
		record, err := records.Get(ctx, domainID, recordID)
		if err != nil {
			log.Fatal(err)
		}
		switch record.Status {
		case dns.OperationStatusReady:
			return
		case dns.OperationStatusFailed:
			log.Fatalf("record %s failed", recordID)
		}
		time.Sleep(5 * time.Second)
	}
	log.Fatalf("timeout waiting for record %s", recordID)
}
