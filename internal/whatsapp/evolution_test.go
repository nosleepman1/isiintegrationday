package whatsapp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEvolutionClientSendTextAndState(t *testing.T) {
	var gotKey, gotNumber, gotText string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("apikey")
		switch r.URL.Path {
		case "/message/sendText/sama-waay":
			var body struct {
				Number string `json:"number"`
				Text   string `json:"text"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			gotNumber = body.Number
			gotText = body.Text
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"key":{"id":"ok"}}`))
		case "/instance/connectionState/sama-waay":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"instance":{"instanceName":"sama-waay","state":"open"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewEvolutionClient(srv.URL, "secret-key", "sama-waay")
	if !c.IsConfigured() {
		t.Fatal("expected client to be configured")
	}

	if err := c.SendText(context.Background(), "221773757077", "Code: 123456"); err != nil {
		t.Fatalf("SendText failed: %v", err)
	}
	if gotKey != "secret-key" || gotNumber != "221773757077" || gotText != "Code: 123456" {
		t.Fatalf("unexpected request: key=%q num=%q text=%q", gotKey, gotNumber, gotText)
	}

	st, err := c.ConnectionState(context.Background())
	if err != nil || !st.Connected || st.State != "open" {
		t.Fatalf("unexpected state: %+v err=%v", st, err)
	}
}
