package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/yezholov/vat-validatior/backend/internal/models"
	"github.com/yezholov/vat-validatior/backend/internal/storage"
	"github.com/yezholov/vat-validatior/backend/internal/vies"
)

type ValidationService struct {
	db    *storage.PostgresStore
	cache *storage.RedisStore
	vies  *vies.Client
}

type ValidationOutcome struct {
	VIESContacted bool
	CacheHit      bool
}

var vatRegexMap = map[string]*regexp.Regexp{
	"AT": regexp.MustCompile(`^U[0-9]{8}$`),                                       // Austria
	"BE": regexp.MustCompile(`^(0[0-9]{9}|[0-9]{10})$`),                           // Belgium
	"BG": regexp.MustCompile(`^[0-9]{9,10}$`),                                     // Bulgaria
	"CY": regexp.MustCompile(`^[0-9]{8}[A-Z]$`),                                   // Cyprus
	"CZ": regexp.MustCompile(`^[0-9]{8,10}$`),                                     // Czech Republic
	"DE": regexp.MustCompile(`^[0-9]{9}$`),                                        // Germany
	"DK": regexp.MustCompile(`^[0-9]{8}$`),                                        // Denmark
	"EE": regexp.MustCompile(`^[0-9]{9}$`),                                        // Estonia
	"EL": regexp.MustCompile(`^[0-9]{9}$`),                                        // Greece (EL, not GR)
	"ES": regexp.MustCompile(`^[A-Z0-9][0-9]{7}[A-Z0-9]$`),                        // Spain
	"FI": regexp.MustCompile(`^[0-9]{8}$`),                                        // Finland
	"FR": regexp.MustCompile(`^[A-Z0-9]{2}[0-9]{9}$`),                             // France
	"HR": regexp.MustCompile(`^[0-9]{11}$`),                                       // Croatia
	"HU": regexp.MustCompile(`^[0-9]{8}$`),                                        // Hungary
	"IE": regexp.MustCompile(`^([0-9]{7}[A-Z]{1,2}|[0-9][A-Z0-9][0-9]{5}[A-Z])$`), // Ireland
	"IT": regexp.MustCompile(`^[0-9]{11}$`),                                       // Italy
	"LT": regexp.MustCompile(`^([0-9]{9}|[0-9]{12})$`),                            // Lithuania
	"LU": regexp.MustCompile(`^[0-9]{8}$`),                                        // Luxembourg
	"LV": regexp.MustCompile(`^[0-9]{11}$`),                                       // Latvia
	"MT": regexp.MustCompile(`^[0-9]{8}$`),                                        // Malta
	"NL": regexp.MustCompile(`^[0-9]{9}B[0-9]{2}$`),                               // Netherlands
	"PL": regexp.MustCompile(`^[0-9]{10}$`),                                       // Poland
	"PT": regexp.MustCompile(`^[0-9]{9}$`),                                        // Portugal
	"RO": regexp.MustCompile(`^[0-9]{2,10}$`),                                     // Romania
	"SE": regexp.MustCompile(`^[0-9]{12}$`),                                       // Sweden
	"SI": regexp.MustCompile(`^[0-9]{8}$`),                                        // Slovenia
	"SK": regexp.MustCompile(`^[0-9]{10}$`),                                       // Slovakia
	"XI": regexp.MustCompile(`^[0-9]{9}$`),                                        // Northern Ireland
}

var viesBypassForSeededVATs = map[string]struct{}{
	"LT000000001":  {},
	"PL0000000001": {},
}

func NewValidationService(db *storage.PostgresStore, cache *storage.RedisStore, viesClient *vies.Client) *ValidationService {
	return &ValidationService{
		db:    db,
		cache: cache,
		vies:  viesClient,
	}
}

func (s *ValidationService) ValidateAndPersist(ctx context.Context, inputVAT string) (*models.VATResponse, string, ValidationOutcome, error) {
	return s.validateAndPersist(ctx, inputVAT, true)
}

func (s *ValidationService) ValidateAndPersistNoCache(ctx context.Context, inputVAT string) (*models.VATResponse, string, ValidationOutcome, error) {
	return s.validateAndPersist(ctx, inputVAT, false)
}

func (s *ValidationService) validateAndPersist(ctx context.Context, inputVAT string, allowCache bool) (*models.VATResponse, string, ValidationOutcome, error) {
	fullVAT, countryCode, vatNumber, err := NormalizeAndSplitVAT(inputVAT)
	if err != nil {
		return nil, "", ValidationOutcome{}, err
	}

	if allowCache {
		cachedResp, err := s.cache.GetVAT(ctx, fullVAT)
		if err != nil {
			log.Printf("[REDIS] Cache read error: %v", err)
		}
		if isCacheHitUsable(cachedResp) {
			return cachedResp, fullVAT, ValidationOutcome{VIESContacted: false, CacheHit: true}, nil
		}
	}

	if shouldBypassVIES(fullVAT) {
		resp, err := s.buildResponseFromStoredTimeline(ctx, fullVAT)
		if err != nil {
			return nil, fullVAT, ValidationOutcome{VIESContacted: false}, fmt.Errorf("%w: %v", ErrInternal, err)
		}
		if err := s.cache.SetVAT(ctx, fullVAT, resp); err != nil {
			log.Printf("[REDIS] Cache write error: %v", err)
		}
		return resp, fullVAT, ValidationOutcome{VIESContacted: false}, nil
	}

	viesResp, rawResp, err := s.vies.CheckVAT(ctx, countryCode, vatNumber)
	if err != nil {
		if errors.Is(err, vies.ErrMSUnavailable) {
			return nil, fullVAT, ValidationOutcome{VIESContacted: true}, fmt.Errorf("%w: %v", ErrCountryOffline, err)
		}
		if errors.Is(err, vies.ErrUnavailable) {
			return nil, fullVAT, ValidationOutcome{VIESContacted: true}, fmt.Errorf("%w: %v", ErrVIESUnavailable, err)
		}
		return nil, fullVAT, ValidationOutcome{VIESContacted: true}, fmt.Errorf("%w: %v", ErrInternal, err)
	}

	validationRecord := &models.VATValidationRecord{
		FullVAT:         fullVAT,
		EntityName:      viesResp.Name,
		EntityAddress:   viesResp.Address,
		IsValid:         viesResp.IsValid,
		LastConfirmedAt: time.Now().UTC(),
		RawResponse:     rawResp,
	}
	if err := s.db.SaveValidationResult(ctx, validationRecord); err != nil {
		return nil, fullVAT, ValidationOutcome{VIESContacted: true}, fmt.Errorf("%w: %v", ErrInternal, err)
	}

	history, err := s.db.GetVATEntityTimeline(ctx, fullVAT)
	if err != nil {
		return nil, fullVAT, ValidationOutcome{VIESContacted: true}, fmt.Errorf("%w: %v", ErrInternal, err)
	}
	viesResp.History = history

	if err := s.cache.SetVAT(ctx, fullVAT, viesResp); err != nil {
		log.Printf("[REDIS] Cache write error: %v", err)
	}

	return viesResp, fullVAT, ValidationOutcome{VIESContacted: true}, nil
}

func (s *ValidationService) ProbeVIESAvailability(ctx context.Context, inputVAT string) error {
	_, countryCode, vatNumber, err := NormalizeAndSplitVAT(inputVAT)
	if err != nil {
		return err
	}

	_, _, err = s.vies.CheckVAT(ctx, countryCode, vatNumber)
	if err != nil {
		if errors.Is(err, vies.ErrMSUnavailable) {
			return ErrCountryOffline
		}
		if errors.Is(err, vies.ErrUnavailable) {
			return ErrVIESUnavailable
		}
		return fmt.Errorf("%w: %v", ErrInternal, err)
	}

	return nil
}

func NormalizeAndSplitVAT(inputVAT string) (fullVAT string, countryCode string, vatNumber string, err error) {
	fullVAT = strings.TrimSpace(strings.ToUpper(inputVAT))
	if len(fullVAT) < 3 || len(fullVAT) > 20 {
		return "", "", "", ErrInvalidVAT
	}

	countryCode = fullVAT[:2]
	vatNumber = fullVAT[2:]

	for _, char := range countryCode {
		if !unicode.IsLetter(char) {
			return "", "", "", ErrInvalidVAT
		}
	}
	for _, char := range vatNumber {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			return "", "", "", ErrInvalidVAT
		}
	}
	if !isValidVATByCountryRegex(countryCode, vatNumber) {
		return "", "", "", ErrInvalidVAT
	}

	return fullVAT, countryCode, vatNumber, nil
}

func isValidVATByCountryRegex(countryCode, vatNumber string) bool {
	pattern, ok := vatRegexMap[countryCode]
	if !ok {
		return false
	}

	return pattern.MatchString(vatNumber)
}

func (s *ValidationService) SetVIESForcedOffline(enabled bool) {
	s.vies.SetForcedOffline(enabled)
}

func (s *ValidationService) IsVIESForcedOffline() bool {
	return s.vies.IsForcedOffline()
}

func isCacheHitUsable(resp *models.VATResponse) bool {
	if resp == nil {
		return false
	}

	// Legacy cached payloads can miss timeline entries; rebuild via DB+VIES path.
	return len(resp.History) > 0
}

func shouldBypassVIES(fullVAT string) bool {
	_, ok := viesBypassForSeededVATs[fullVAT]
	return ok
}

func (s *ValidationService) buildResponseFromStoredTimeline(ctx context.Context, fullVAT string) (*models.VATResponse, error) {
	history, err := s.db.GetVATEntityTimeline(ctx, fullVAT)
	if err != nil {
		return nil, err
	}
	if len(history) == 0 {
		return nil, fmt.Errorf("no seeded history found for vat %s", fullVAT)
	}

	latest := history[len(history)-1]
	return &models.VATResponse{
		VATNumber:   fullVAT,
		IsValid:     true,
		Name:        latest.Name,
		Address:     latest.Address,
		RequestDate: time.Now().UTC(),
		History:     history,
	}, nil
}
