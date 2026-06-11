package queue

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/hibiken/asynq"
)

const (
	TypeVATValidateTask    = "vat:validate"
	TypeAdminMagicLinkTask = "admin:magic-link-email"
	DefaultQueueName       = "vat_validation"
)

type VATValidateTaskPayload struct {
	VATNumber string `json:"vatNumber"`
	Email     string `json:"email"`
}

type AdminMagicLinkPayload struct {
	Email string `json:"email"`
	Link  string `json:"link"`
}

func NewVATValidationTask(payload VATValidateTaskPayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeVATValidateTask, data), nil
}

func NewAdminMagicLinkTask(payload AdminMagicLinkPayload) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeAdminMagicLinkTask, data), nil
}

func BuildDeterministicTaskID(email, vatNumber string) string {
	normalized := strings.ToLower(strings.TrimSpace(email)) + "|" + strings.ToUpper(strings.TrimSpace(vatNumber))
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}
