package vies

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/yezholov/vat-validatior/backend/internal/models"
)

const viesRESTURL = "https://ec.europa.eu/taxation_customs/vies/rest-api/check-vat-number"

var (
	ErrUnavailable   = errors.New("vies unavailable")
	ErrMSUnavailable = fmt.Errorf("%w: member state offline", ErrUnavailable)
)

type Client struct {
	httpClient    *http.Client
	mu            sync.RWMutex
	forcedOffline bool
}

func NewClient(timeout time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) SetForcedOffline(enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.forcedOffline = enabled
}

func (c *Client) IsForcedOffline() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.forcedOffline
}

// viesRequest is the payload expected by the VIES API
type viesRequest struct {
	CountryCode string `json:"countryCode"`
	VATNumber   string `json:"vatNumber"`
}

// viesResponse matches the exact JSON returned by VIES
type viesResponse struct {
	CountryCode            string `json:"countryCode"`
	VATNumber              string `json:"vatNumber"`
	RequestDate            string `json:"requestDate"`
	Valid                  bool   `json:"valid"`
	RequestIdentifier      string `json:"requestIdentifier"`
	Name                   string `json:"name"`
	Address                string `json:"address"`
	TraderName             string `json:"traderName"`
	TraderStreet           string `json:"traderStreet"`
	TraderPostalCode       string `json:"traderPostalCode"`
	TraderCity             string `json:"traderCity"`
	TraderCompanyType      string `json:"traderCompanyType"`
	TraderNameMatch        string `json:"traderNameMatch"`
	TraderStreetMatch      string `json:"traderStreetMatch"`
	TraderPostalCodeMatch  string `json:"traderPostalCodeMatch"`
	TraderCityMatch        string `json:"traderCityMatch"`
	TraderCompanyTypeMatch string `json:"traderCompanyTypeMatch"`
}

type viesErrorWrapperResponse struct {
	ActionSucceed *bool `json:"actionSucceed"`
	ErrorWrappers []struct {
		Error string `json:"error"`
	} `json:"errorWrappers"`
}

func (c *Client) CheckVAT(ctx context.Context, countryCode, vatNumber string) (*models.VATResponse, []byte, error) {
	if c.IsForcedOffline() {
		return nil, nil, fmt.Errorf("%w: forced offline mode", ErrUnavailable)
	}

	reqBody, err := json.Marshal(viesRequest{
		CountryCode: countryCode,
		VATNumber:   vatNumber,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, viesRESTURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, nil, fmt.Errorf("%w: request timeout", ErrUnavailable)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, nil, fmt.Errorf("%w: request timeout", ErrUnavailable)
		}
		return nil, nil, fmt.Errorf("vies api request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusServiceUnavailable {
			return nil, nil, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
		}
		return nil, nil, fmt.Errorf("vies api returned status: %d", resp.StatusCode)
	}

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if err := classifyWrappedError(rawBody); err != nil {
		return nil, nil, err
	}

	var vResp viesResponse
	if err := json.Unmarshal(rawBody, &vResp); err != nil {
		return nil, nil, fmt.Errorf("failed to decode response: %w", err)
	}
	if strings.TrimSpace(vResp.CountryCode) == "" || strings.TrimSpace(vResp.VATNumber) == "" {
		return nil, nil, fmt.Errorf("vies returned incomplete payload")
	}

	requestDate, err := time.Parse(time.RFC3339, vResp.RequestDate)
	if err != nil {
		requestDate = time.Now().UTC()
	}

	return &models.VATResponse{
		VATNumber:   vResp.CountryCode + vResp.VATNumber,
		IsValid:     vResp.Valid,
		Name:        sanitizeOptionalField(vResp.Name),
		Address:     sanitizeOptionalField(vResp.Address),
		RequestDate: requestDate,
	}, rawBody, nil
}

func sanitizeOptionalField(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || trimmed == "---" || trimmed == "NOT_PROCESSED" {
		return ""
	}
	return trimmed
}

func classifyWrappedError(rawBody []byte) error {
	var wrapped viesErrorWrapperResponse
	if err := json.Unmarshal(rawBody, &wrapped); err != nil {
		return nil
	}

	if wrapped.ActionSucceed == nil || *wrapped.ActionSucceed {
		return nil
	}

	backendCode := ""
	if len(wrapped.ErrorWrappers) > 0 {
		backendCode = strings.TrimSpace(wrapped.ErrorWrappers[0].Error)
	}
	if backendCode == "MS_UNAVAILABLE" {
		return fmt.Errorf("%w: backend wrapper %s", ErrMSUnavailable, backendCode)
	}
	if backendCode != "" {
		return fmt.Errorf("vies wrapper error: %s", backendCode)
	}
	return fmt.Errorf("vies wrapper error: actionSucceed=false")
}
