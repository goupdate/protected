package protected

import (
	"encoding/json"
	"sync"
	"testing"
)

// TestJSONMarshal tests JSON marshaling functionality
func TestJSONMarshal(t *testing.T) {
	t.Run("marshal basic types", func(t *testing.T) {
		// Test with bool
		protBool := New(true)
		data, err := json.Marshal(protBool)
		if err != nil {
			t.Errorf("Failed to marshal bool: %v", err)
		}
		if string(data) != "true" {
			t.Errorf("Expected 'true', got '%s'", string(data))
		}

		// Test with int
		protInt := New(42)
		data, err = json.Marshal(protInt)
		if err != nil {
			t.Errorf("Failed to marshal int: %v", err)
		}
		if string(data) != "42" {
			t.Errorf("Expected '42', got '%s'", string(data))
		}

		// Test with string
		protStr := New("test")
		data, err = json.Marshal(protStr)
		if err != nil {
			t.Errorf("Failed to marshal string: %v", err)
		}
		if string(data) != `"test"` {
			t.Errorf("Expected '\"test\"', got '%s'", string(data))
		}
	})

	t.Run("marshal slice", func(t *testing.T) {
		protSlice := New([]ConfigVirtualMinersFilter{
			{Filter: "filter1"},
			{Filter: "filter2"},
		})

		data, err := json.Marshal(protSlice)
		if err != nil {
			t.Errorf("Failed to marshal slice: %v", err)
		}

		expected := `[{"filter":"filter1"},{"filter":"filter2"}]`
		if string(data) != expected {
			t.Errorf("Expected '%s', got '%s'", expected, string(data))
		}
	})
}

// TestJSONUnmarshal tests JSON unmarshaling functionality
func TestJSONUnmarshal(t *testing.T) {
	t.Run("unmarshal basic types", func(t *testing.T) {
		// Test with bool
		var protBool Protected[bool]
		err := json.Unmarshal([]byte("true"), &protBool)
		if err != nil {
			t.Errorf("Failed to unmarshal bool: %v", err)
		}
		if protBool.Get() != true {
			t.Errorf("Expected true, got %v", protBool.Get())
		}

		// Test with int
		var protInt Protected[int]
		err = json.Unmarshal([]byte("42"), &protInt)
		if err != nil {
			t.Errorf("Failed to unmarshal int: %v", err)
		}
		if protInt.Get() != 42 {
			t.Errorf("Expected 42, got %v", protInt.Get())
		}

		// Test with string
		var protStr Protected[string]
		err = json.Unmarshal([]byte(`"test"`), &protStr)
		if err != nil {
			t.Errorf("Failed to unmarshal string: %v", err)
		}
		if protStr.Get() != "test" {
			t.Errorf("Expected 'test', got '%s'", protStr.Get())
		}
	})

	t.Run("unmarshal slice", func(t *testing.T) {
		var protSlice Protected[[]ConfigVirtualMinersFilter]
		data := `[{"filter":"filter1"},{"filter":"filter2"}]`

		err := json.Unmarshal([]byte(data), &protSlice)
		if err != nil {
			t.Errorf("Failed to unmarshal slice: %v", err)
		}

		val := protSlice.Get()
		if len(val) != 2 {
			t.Errorf("Expected 2 elements, got %d", len(val))
		}
		if val[0].Filter != "filter1" {
			t.Errorf("Expected 'filter1', got '%s'", val[0].Filter)
		}
		if val[1].Filter != "filter2" {
			t.Errorf("Expected 'filter2', got '%s'", val[1].Filter)
		}
	})
}

// TestJSONRoundTrip tests marshaling followed by unmarshaling
func TestJSONRoundTrip(t *testing.T) {
	type TestConfig struct {
		Enabled *Protected[bool]                        `json:"enabled"`
		Count   *Protected[int]                         `json:"count"`
		Filters *Protected[[]ConfigVirtualMinersFilter] `json:"filters"`
		Name    *Protected[string]                      `json:"name"`
	}

	original := TestConfig{
		Enabled: New(true),
		Count:   New(100),
		Filters: New([]ConfigVirtualMinersFilter{
			{Filter: "filterA"},
			{Filter: "filterB"},
		}),
		Name: New("test config"),
	}

	// Marshal to JSON
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	// Unmarshal from JSON
	var restored TestConfig
	err = json.Unmarshal(data, &restored)
	if err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	// Verify values
	if restored.Enabled.Get() != original.Enabled.Get() {
		t.Errorf("Enabled mismatch: expected %v, got %v", original.Enabled.Get(), restored.Enabled.Get())
	}
	if restored.Count.Get() != original.Count.Get() {
		t.Errorf("Count mismatch: expected %v, got %v", original.Count.Get(), restored.Count.Get())
	}
	if restored.Name.Get() != original.Name.Get() {
		t.Errorf("Name mismatch: expected %v, got %v", original.Name.Get(), restored.Name.Get())
	}

	originalFilters := original.Filters.Get()
	restoredFilters := restored.Filters.Get()
	if len(restoredFilters) != len(originalFilters) {
		t.Errorf("Filters length mismatch: expected %d, got %d", len(originalFilters), len(restoredFilters))
	}
	for i, filter := range originalFilters {
		if restoredFilters[i].Filter != filter.Filter {
			t.Errorf("Filter %d mismatch: expected %s, got %s", i, filter.Filter, restoredFilters[i].Filter)
		}
	}
}

// TestConcurrentJSONAccess tests that JSON operations are thread-safe
func TestConcurrentJSONAccess(t *testing.T) {
	prot := New([]ConfigVirtualMinersFilter{
		{Filter: "initial"},
	})

	var wg sync.WaitGroup
	numGoroutines := 10

	// Concurrent readers and writers
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// Writer - update the value
			prot.Update(func(val []ConfigVirtualMinersFilter) []ConfigVirtualMinersFilter {
				return append(val, ConfigVirtualMinersFilter{Filter: string(rune('A' + id))})
			})

			// Reader - marshal to JSON
			_, err := json.Marshal(prot)
			if err != nil {
				t.Errorf("Failed to marshal in goroutine %d: %v", id, err)
			}
		}(i)
	}

	wg.Wait()

	// Verify final state
	val := prot.Get()
	if len(val) != numGoroutines+1 { // +1 for initial
		t.Errorf("Expected %d filters, got %d", numGoroutines+1, len(val))
	}
}

// ConfigVirtualMinersFilter is used in tests
type ConfigVirtualMinersFilter struct {
	Filter string `json:"filter"`
}
