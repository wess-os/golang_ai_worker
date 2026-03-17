package processor

import (
	"encoding/json"
	"testing"
)

func TestTaskUnmarshaling(t *testing.T) {
	payload := `{"id": 42, "prompt": "Translate this to Portuguese."}`

	var task Task
	err := json.Unmarshal([]byte(payload), &task)

	if err != nil {
		t.Fatalf("Expected no error during unmarshal, got: %v", err)
	}

	if task.ID != 42 {
		t.Errorf("Expected Task ID 42, got %d", task.ID)
	}

	if task.Prompt != "Translate this to Portuguese." {
		t.Errorf("Expected Prompt 'Translate this to Portuguese.', got '%s'", task.Prompt)
	}
}
