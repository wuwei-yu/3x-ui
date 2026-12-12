package panel

import "testing"

// Existing sponsor tests exercise the fetch path, so they run with the feature enabled.
func init() { sponsorsDisabled = false }

func TestGetSponsorsDisabledReturnsEmpty(t *testing.T) {
	sponsorsDisabled = true
	defer func() { sponsorsDisabled = false }()

	list, err := (&PanelService{}).GetSponsors()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list.Sponsors) != 0 {
		t.Fatalf("expected no sponsors, got %d", len(list.Sponsors))
	}
}
