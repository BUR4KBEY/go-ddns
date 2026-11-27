package cloudflare

import (
	"context"
	"fmt"

	"github.com/cloudflare/cloudflare-go/v7/dns"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

// Only the dns package is imported: the SDK root package (and its F helper)
// links every Cloudflare API service and more than doubles the binary size,
// so request fields are set directly instead.

type Client struct {
	records *dns.RecordService
}

// NewClient initializes a new Cloudflare client using an API token.
func NewClient(token string) *Client {
	return &Client{records: dns.NewRecordService(option.WithEnvironmentProduction(), option.WithAPIToken(token))}
}

// UpdateTXTRecord updates or creates a TXT record with the given content.
// `name` should be the full domain name (e.g., "my-ip.example.com").
func (c *Client) UpdateTXTRecord(ctx context.Context, zoneID, name, content string) error {
	// Cloudflare expects TXT record content to be wrapped in quotation marks.
	quotedContent := fmt.Sprintf(`"%s"`, content)

	var list dns.RecordListParams
	list.ZoneID.Value, list.ZoneID.Present = zoneID, true
	list.Type.Value, list.Type.Present = dns.RecordListParamsTypeTXT, true
	// Name filters are case-insensitive, so "Domain.TLD" still matches "domain.tld".
	list.Name.Value.Exact.Value, list.Name.Value.Exact.Present, list.Name.Present = name, true, true

	page, err := c.records.List(ctx, list)
	if err != nil {
		return fmt.Errorf("failed to list DNS records: %w", err)
	}

	var record dns.TXTRecordParam
	record.Type.Value, record.Type.Present = dns.TXTRecordTypeTXT, true
	record.Name.Value, record.Name.Present = name, true
	record.Content.Value, record.Content.Present = quotedContent, true
	record.TTL.Value, record.TTL.Present = 300, true

	if len(page.Result) > 0 {
		existing := page.Result[0]
		if existing.Content == quotedContent {
			return nil // No change required
		}

		params := dns.RecordUpdateParams{Body: record}
		params.ZoneID.Value, params.ZoneID.Present = zoneID, true
		if _, err = c.records.Update(ctx, existing.ID, params); err != nil {
			return fmt.Errorf("failed to update DNS record: %w", err)
		}
		return nil
	}

	// Record doesn't exist, create it
	params := dns.RecordNewParams{Body: record}
	params.ZoneID.Value, params.ZoneID.Present = zoneID, true
	if _, err = c.records.New(ctx, params); err != nil {
		return fmt.Errorf("failed to create DNS record: %w", err)
	}

	return nil
}
