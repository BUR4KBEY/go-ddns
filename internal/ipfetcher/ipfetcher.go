package ipfetcher

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
)

const defaultURL = "https://api.ipify.org"

// FetchPublicIP retrieves the public IP address from api.ipify.org.
// The response is validated so an error page is never published as an IP.
func FetchPublicIP(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, defaultURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status from %s: %s", defaultURL, resp.Status)
	}

	// An IP address is at most 45 bytes; anything longer is not one.
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return "", err
	}
	ip, err := netip.ParseAddr(strings.TrimSpace(string(body)))
	if err != nil {
		return "", fmt.Errorf("invalid IP from %s: %w", defaultURL, err)
	}
	return ip.String(), nil
}
