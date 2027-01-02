package base

import (
	"strings"
	"sync"
	"testing"
)

type validateSample struct {
	Name string `validate:"required,min=3" label:"名称"`
	Age  int    `validate:"min=18"`
}

// Concurrent validation must be race-free: translator registration used
// to happen inside every failing request. Run with -race.
func TestValidateInputStructConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				msg, err := ValidateInputStruct(&validateSample{Name: "", Age: 3})
				if err == nil || msg == "" {
					t.Errorf("expected validation error, got msg=%q err=%v", msg, err)
					return
				}
				if _, err := ValidateInputStruct(&validateSample{Name: "abc", Age: 20}); err != nil {
					t.Errorf("valid struct rejected: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	msg, _ := ValidateInputStruct(&validateSample{Name: "", Age: 3})
	if !strings.Contains(msg, "名称") {
		t.Errorf("translated message should use label, got %q", msg)
	}
}
