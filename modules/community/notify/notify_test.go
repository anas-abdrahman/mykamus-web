package notify_test

import (
	"slices"
	"testing"

	"app/modules/community/notify"
)

func TestMentions(t *testing.T) {
	got := notify.Mentions("@ali tanya @siti_1, sekali lagi @ali. bukan mail@example.com atau @ab")
	if want := []string{"ali", "siti_1"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
