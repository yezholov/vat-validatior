package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/yezholov/vat-validatior/backend/internal/notify"
	"github.com/yezholov/vat-validatior/backend/internal/queue"
)

type FailureHandler struct {
	redisClient *redis.Client
	emailSender notify.EmailSender
}

func NewFailureHandler(redisClient *redis.Client, emailSender notify.EmailSender) *FailureHandler {
	return &FailureHandler{
		redisClient: redisClient,
		emailSender: emailSender,
	}
}

func (h *FailureHandler) HandleError(ctx context.Context, task *asynq.Task, err error) {
	if task.Type() != queue.TypeVATValidateTask {
		return
	}

	if !isFinalAttempt(ctx) {
		return
	}

	var payload queue.VATValidateTaskPayload
	if unmarshalErr := json.Unmarshal(task.Payload(), &payload); unmarshalErr != nil {
		log.Printf("[ASYNQ] Failure handler payload decode error: %v", unmarshalErr)
		return
	}

	taskID, taskIDOk := asynq.GetTaskID(ctx)
	if !taskIDOk || taskID == "" {
		taskID = queue.BuildDeterministicTaskID(payload.Email, payload.VATNumber)
	}

	markerKey := fmt.Sprintf("failure-notified:%s", taskID)
	created, setErr := h.redisClient.SetNX(ctx, markerKey, "1", 0).Result()
	if setErr != nil {
		log.Printf("[ASYNQ] Failure handler marker set error: %v", setErr)
		return
	}
	if !created {
		return
	}

	if sendErr := h.emailSender.SendValidationFailureFinal(payload.Email, payload.VATNumber); sendErr != nil {
		log.Printf("[ASYNQ] Failure email send error: %v", sendErr)
	}
}

func isFinalAttempt(ctx context.Context) bool {
	retryCount, retryOk := asynq.GetRetryCount(ctx)
	if !retryOk {
		return false
	}

	maxRetry, maxRetryOk := asynq.GetMaxRetry(ctx)
	if !maxRetryOk {
		return false
	}

	return retryCount >= maxRetry
}
