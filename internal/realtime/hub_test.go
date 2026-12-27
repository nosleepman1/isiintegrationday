package realtime

import (
	"encoding/json"
	"testing"
	"time"

	"isiintegrationday/internal/domain"
)

func TestHubPublishAndSubscribe(t *testing.T) {
	hub := NewHub()
	ch := hub.Subscribe()
	defer hub.Unsubscribe(ch)

	want := domain.Notification{
		ID:      "notif-1",
		Type:    "CASH_PAYMENT_RECORDED",
		Title:   "Paiement Cash",
		Message: "6500 FCFA encaissé",
	}
	hub.Publish(want)

	select {
	case raw := <-ch:
		var got domain.Notification
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.ID != want.ID || got.Title != want.Title {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for hub notification")
	}
}
