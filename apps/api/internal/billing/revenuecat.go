package billing

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Subscriber is the part of a RevenueCat customer the server stores: whether
// the "pro" entitlement is active, when it lapses (nil for a lifetime
// purchase), and the store it was bought in.
type Subscriber struct {
	Entitled  bool
	ExpiresAt *time.Time
	Store     string
}

// RevenueCat is the slice of RevenueCat's REST API the server uses. Jobs and
// handlers take the interface so tests can fake it.
type RevenueCat interface {
	GetSubscriber(ctx context.Context, appUserID string) (Subscriber, error)
	DeleteSubscriber(ctx context.Context, appUserID string) error
}

// RevenueCatClient calls RevenueCat's v1 REST API with a secret key.
type RevenueCatClient struct {
	BaseURL   string
	SecretKey string
	HTTP      *http.Client
	Now       func() time.Time
}

// NewRevenueCatClient returns a client for the production v1 API. A nil
// http.Client gets a 10-second timeout.
func NewRevenueCatClient(secretKey string, hc *http.Client) *RevenueCatClient {
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	return &RevenueCatClient{BaseURL: "https://api.revenuecat.com/v1", SecretKey: secretKey, HTTP: hc, Now: time.Now}
}

type rcCustomer struct {
	Subscriber struct {
		Entitlements map[string]struct {
			ExpiresDate            *time.Time `json:"expires_date"`
			GracePeriodExpiresDate *time.Time `json:"grace_period_expires_date"`
			ProductIdentifier      string     `json:"product_identifier"`
		} `json:"entitlements"`
		Subscriptions map[string]struct {
			Store string `json:"store"`
		} `json:"subscriptions"`
		NonSubscriptions map[string][]struct {
			Store string `json:"store"`
		} `json:"non_subscriptions"`
	} `json:"subscriber"`
}

// GetSubscriber reads the customer's "pro" entitlement. RevenueCat lists
// expired entitlements too, so activity is decided here: a null expiry is a
// lifetime purchase, otherwise the later of the expiry and any billing grace
// period must be in the future. A non-2xx response is an error, so callers
// running in River retry rather than downgrading on a RevenueCat outage.
func (c *RevenueCatClient) GetSubscriber(ctx context.Context, appUserID string) (Subscriber, error) {
	resp, err := c.do(ctx, http.MethodGet, appUserID)
	if err != nil {
		return Subscriber{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return Subscriber{}, fmt.Errorf("revenuecat: GET subscriber: status %d", resp.StatusCode)
	}
	var body rcCustomer
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Subscriber{}, fmt.Errorf("revenuecat: decoding subscriber: %w", err)
	}
	ent, ok := body.Subscriber.Entitlements[EntitlementID]
	if !ok {
		return Subscriber{}, nil
	}
	sub := Subscriber{}
	if s, ok := body.Subscriber.Subscriptions[ent.ProductIdentifier]; ok {
		sub.Store = s.Store
	} else if purchases := body.Subscriber.NonSubscriptions[ent.ProductIdentifier]; len(purchases) > 0 {
		sub.Store = purchases[0].Store
	}
	if ent.ExpiresDate == nil {
		sub.Entitled = true
		return sub, nil
	}
	expiry := *ent.ExpiresDate
	if g := ent.GracePeriodExpiresDate; g != nil && g.After(expiry) {
		expiry = *g
	}
	sub.ExpiresAt = &expiry
	sub.Entitled = expiry.After(c.Now())
	return sub, nil
}

// DeleteSubscriber removes the customer at RevenueCat. A customer RevenueCat
// never knew about (404) is already gone, which is success.
func (c *RevenueCatClient) DeleteSubscriber(ctx context.Context, appUserID string) error {
	resp, err := c.do(ctx, http.MethodDelete, appUserID)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode/100 != 2 && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("revenuecat: DELETE subscriber: status %d", resp.StatusCode)
	}
	return nil
}

func (c *RevenueCatClient) do(ctx context.Context, method, appUserID string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+"/subscribers/"+url.PathEscape(appUserID), nil)
	if err != nil {
		return nil, fmt.Errorf("revenuecat: building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.SecretKey)
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("revenuecat: %s subscriber: %w", method, err)
	}
	return resp, nil
}
