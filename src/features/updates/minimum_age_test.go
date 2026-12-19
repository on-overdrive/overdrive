package updates

import (
	"testing"
	"time"
)

func TestMinimumReleaseAgeKeepsTheChoices(t *testing.T) {
	service := NewService(memorySettings{})
	if days := service.MinimumReleaseAge(); days != 0 {
		t.Fatalf("minimum age = %d; want none until chosen", days)
	}
	if err := service.SetMinimumReleaseAge(3); err != nil {
		t.Fatal(err)
	}
	if days, age := service.MinimumReleaseAge(), MinimumAgeOf(service); days != 3 || age != 72*time.Hour {
		t.Fatalf("minimum age = %d days, %s", days, age)
	}
	if err := service.SetMinimumReleaseAge(2); err == nil {
		t.Fatal("two days should be refused")
	}
}
