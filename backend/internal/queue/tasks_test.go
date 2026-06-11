package queue

import (
	"encoding/json"
	"testing"
)

func TestBuildDeterministicTaskID_Normalization(t *testing.T) {
	t.Parallel()

	id1 := BuildDeterministicTaskID("User@Example.com", " lt100007339412 ")
	id2 := BuildDeterministicTaskID("user@example.com", "LT100007339412")
	id3 := BuildDeterministicTaskID("other@example.com", "LT100007339412")

	if id1 != id2 {
		t.Fatalf("expected normalized ids to match")
	}
	if id1 == id3 {
		t.Fatalf("expected different payload to produce different id")
	}
}

func TestNewVATValidationTask(t *testing.T) {
	t.Parallel()

	payload := VATValidateTaskPayload{
		VATNumber: "LT100007339412",
		Email:     "user@example.com",
	}

	task, err := NewVATValidationTask(payload)
	if err != nil {
		t.Fatalf("unexpected error creating task: %v", err)
	}
	if task.Type() != TypeVATValidateTask {
		t.Fatalf("task type mismatch: got %s want %s", task.Type(), TypeVATValidateTask)
	}

	var decoded VATValidateTaskPayload
	if err := json.Unmarshal(task.Payload(), &decoded); err != nil {
		t.Fatalf("failed to decode task payload: %v", err)
	}
	if decoded != payload {
		t.Fatalf("payload mismatch: got %+v want %+v", decoded, payload)
	}
}
