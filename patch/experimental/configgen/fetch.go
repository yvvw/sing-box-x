package configgen

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sagernet/sing-box/experimental/configgen/subscription"
	"github.com/sagernet/sing-box/option"
	"golang.org/x/sync/errgroup"
)

const (
	fetchTimeout = 30 * time.Second
	userAgent    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36"
)

func fetchSubscriptions(ctx context.Context, cfg *Config, client *http.Client) ([][]option.Outbound, error) {
	if client == nil {
		client = &http.Client{Timeout: fetchTimeout}
	}

	results := make([][]option.Outbound, len(cfg.Subscriptions))
	g, gctx := errgroup.WithContext(ctx)

	for i, sub := range cfg.Subscriptions {
		g.Go(func() error {
			outbounds, err := loadSubscription(gctx, cfg.baseDir, sub, client)
			if err != nil {
				return fmt.Errorf("subscription %q: %w", sub.Name, err)
			}
			results[i] = outbounds
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

func loadSubscription(ctx context.Context, baseDir string, sub Subscription, client *http.Client) ([]option.Outbound, error) {
	raw, err := readSubscriptionSource(ctx, baseDir, sub, client)
	if err != nil {
		return nil, err
	}
	return subscription.Parse(ctx, raw)
}

func readSubscriptionSource(ctx context.Context, baseDir string, sub Subscription, client *http.Client) ([]byte, error) {
	switch {
	case sub.URL != "":
		return httpGet(ctx, client, sub.URL)
	case sub.Content != "":
		return []byte(sub.Content), nil
	case sub.File != "":
		return readInput(baseDir, sub.File)
	default:
		return nil, fmt.Errorf("no source configured")
	}
}

func httpGet(ctx context.Context, client *http.Client, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}
