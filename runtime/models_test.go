package runtime

import (
	"encoding/json"
	"testing"
)

func TestGeneratedRuntimeModels(t *testing.T) {
	var decision ValidationDecision
	if err := json.Unmarshal([]byte(`{"reason":"denied"}`), &decision); err != nil || decision.Valid != nil {
		t.Fatalf("missing valid: %+v %v", decision, err)
	}
	if err := json.Unmarshal([]byte(`{"valid":false,"reason":"denied"}`), &decision); err != nil || decision.Valid == nil || *decision.Valid {
		t.Fatalf("denial: %+v %v", decision, err)
	}
	for _, value := range []string{"9223372036854775807", "null", "1.000000000000000001"} {
		var entry ConfigEntry
		if err := json.Unmarshal([]byte(`{"value":`+value+`}`), &entry); err != nil || string(entry.Value) != value {
			t.Fatal(entry, err)
		}
	}
	raw, err := json.Marshal(ValidationRequestBody{APIKey: "test", Scope: "read"})
	if err != nil || string(raw) != `{"api_key":"test","scope":"read"}` {
		t.Fatal(string(raw), err)
	}
}

func TestGeneratedEnums(t *testing.T) {
	if !ConfigurationEntrySourceProductDefault.Valid() || ConfigurationEntrySource("unknown").Valid() ||
		!ConfigurationEntryValueTypeInt.Valid() || ConfigurationEntryValueType("").Valid() {
		t.Fatal("configuration enums disagree with the contract")
	}
}
