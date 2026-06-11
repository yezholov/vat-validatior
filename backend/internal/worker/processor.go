package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/mail"

	"github.com/hibiken/asynq"
	"github.com/yezholov/vat-validatior/backend/internal/analytics"
	"github.com/yezholov/vat-validatior/backend/internal/notify"
	"github.com/yezholov/vat-validatior/backend/internal/queue"
	"github.com/yezholov/vat-validatior/backend/internal/service"
)

type Processor struct {
	validationService *service.ValidationService
	emailSender       notify.EmailSender
	analytics         *analytics.Collector
}

func NewProcessor(validationService *service.ValidationService, emailSender notify.EmailSender, analyticsCollector *analytics.Collector) *Processor {
	return &Processor{
		validationService: validationService,
		emailSender:       emailSender,
		analytics:         analyticsCollector,
	}
}

func (p *Processor) ProcessVATValidationTask(ctx context.Context, task *asynq.Task) error {
	var payload queue.VATValidateTaskPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("%w: malformed payload", asynq.SkipRetry)
	}
	log.Printf("[ASYNQ] Processing queue task type=%s vat=%s email=%s", task.Type(), payload.VATNumber, payload.Email)

	if _, err := mail.ParseAddress(payload.Email); err != nil {
		return fmt.Errorf("%w: invalid email", asynq.SkipRetry)
	}

	result, fullVAT, outcome, err := p.validationService.ValidateAndPersistNoCache(ctx, payload.VATNumber)
	if err != nil {
		if errors.Is(err, service.ErrCountryOffline) {
			log.Printf("[ASYNQ] Country-offline (retryable) vat=%s email=%s err=%v", payload.VATNumber, payload.Email, err)
			return err
		}
		if service.IsRetryable(err) {
			log.Printf("[ASYNQ] Retryable queue task error vat=%s email=%s err=%v", payload.VATNumber, payload.Email, err)
			return err
		}
		if errors.Is(err, service.ErrInvalidVAT) {
			log.Printf("[ASYNQ] Skip retry invalid VAT vat=%s email=%s", payload.VATNumber, payload.Email)
			return fmt.Errorf("%w: invalid vat number", asynq.SkipRetry)
		}
		log.Printf("[ASYNQ] Queue task failed vat=%s email=%s err=%v", payload.VATNumber, payload.Email, err)
		return err
	}

	if err := p.emailSender.SendValidationSuccess(payload.Email, fullVAT); err != nil {
		log.Printf("[ASYNQ] Queue success email send failed vat=%s email=%s err=%v", fullVAT, payload.Email, err)
		return err
	}

	p.recordSuccessAnalytics(ctx, payload.Email, outcome.CacheHit)

	_ = result
	log.Printf("[ASYNQ] Queue task completed vat=%s email=%s", fullVAT, payload.Email)
	return nil
}

func (p *Processor) recordSuccessAnalytics(ctx context.Context, email string, cacheHit bool) {
	if p.analytics == nil {
		return
	}

	p.analytics.RecordAsync(ctx, analytics.Event{
		SessionID:  email,
		Source:     analytics.SourceWorker,
		Success:    true,
		CacheHit:   cacheHit,
		DurationMs: 0,
	})
}

func (p *Processor) ProcessAdminMagicLinkTask(ctx context.Context, task *asynq.Task) error {
	var payload queue.AdminMagicLinkPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("%w: malformed payload", asynq.SkipRetry)
	}
	log.Printf("[ADMIN] Processing admin magic-link task email=%s", payload.Email)

	if _, err := mail.ParseAddress(payload.Email); err != nil {
		return fmt.Errorf("%w: invalid email", asynq.SkipRetry)
	}
	if payload.Link == "" {
		return fmt.Errorf("%w: empty link", asynq.SkipRetry)
	}

	if err := p.emailSender.SendAdminMagicLink(payload.Email, payload.Link); err != nil {
		log.Printf("[ADMIN] Admin magic-link email send failed email=%s err=%v", payload.Email, err)
		return err
	}

	log.Printf("[ADMIN] Admin magic-link email sent email=%s", payload.Email)
	return nil
}
