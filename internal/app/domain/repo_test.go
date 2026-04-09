package domain_test

import (
	"testing"

	"github.com/berrybytes/01cloud-helm-cd/internal/app/domain"
)

func TestRepo(t *testing.T) {
	tests := []struct {
		name, url                 string
		expectedName, expectedUrl string
	}{
		{"", "", "", ""},
		{"", "", "", ""},
		{"", "", "", ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			parameter := domain.Repo{}
			if parameter.Name != tt.expectedName {
				t.Errorf("got %q, want %q", parameter.Name, tt.expectedName)
			}
			if parameter.URL != tt.expectedUrl {
				t.Errorf("got %q, want %q", parameter.URL, tt.expectedUrl)
			}
		})
	}
}
