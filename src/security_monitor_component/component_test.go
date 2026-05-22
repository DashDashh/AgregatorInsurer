package security_monitor_component

import (
	"errors"
	"testing"

	"github.com/kirilltahmazidi/aggregator/src/shared/domain"
	"github.com/kirilltahmazidi/aggregator/src/shared/models"
)

type captureSink struct {
	alerts []Alert
}

func (s *captureSink) Emit(alert Alert) {
	s.alerts = append(s.alerts, alert)
}

type fakeAlertStore struct {
	saved []*domain.SecurityAlert
	err   error
}

func (s *fakeAlertStore) SaveSecurityAlert(alert *domain.SecurityAlert) error {
	s.saved = append(s.saved, alert)
	return s.err
}

func TestNewUsesDefaultSinkWhenNil(t *testing.T) {
	monitor := New(nil)

	if monitor == nil || monitor.sink == nil {
		t.Fatal("monitor sink is nil")
	}
}

func TestStoreSinkPersistsAlertAndForwardsToNextSink(t *testing.T) {
	store := &fakeAlertStore{}
	next := &captureSink{}
	alert := newAlert(" code ", " high ", " source ", " order-1 ", " message ")

	StoreSink{Store: store, Next: next}.Emit(alert)

	if len(next.alerts) != 1 {
		t.Fatalf("next alerts = %d, want 1", len(next.alerts))
	}
	if len(store.saved) != 1 {
		t.Fatalf("saved alerts = %d, want 1", len(store.saved))
	}
	if store.saved[0].Code != "code" || store.saved[0].OrderID != "order-1" {
		t.Fatalf("saved alert = %+v", store.saved[0])
	}
}

func TestStoreSinkIgnoresNilStoreAndStoreErrors(t *testing.T) {
	alert := newAlert("incident_reported", "high", "incident", "order-1", "message")

	StoreSink{}.Emit(alert)
	StoreSink{Store: &fakeAlertStore{err: errors.New("db down")}}.Emit(alert)
}

func TestIncidentReportedEmitsHighSeverityAlert(t *testing.T) {
	sink := &captureSink{}
	monitor := New(sink)

	alert := monitor.IncidentReported(domain.Incident{OrderID: "order-1"})

	if alert.Code != "incident_reported" || alert.Severity != "high" || alert.OrderID != "order-1" {
		t.Fatalf("alert = %+v", alert)
	}
	if len(sink.alerts) != 1 {
		t.Fatalf("sink alerts = %d, want 1", len(sink.alerts))
	}
}

func TestOrderFailedEmitsAlertWithReason(t *testing.T) {
	sink := &captureSink{}
	monitor := New(sink)

	alert := monitor.OrderFailed(models.OrderResultPayload{
		OrderID: "order-1",
		Reason:  "drone_lost",
	})

	if alert.Code != "operator_reported_failure" || alert.Severity != "high" || alert.Message != "drone_lost" {
		t.Fatalf("alert = %+v", alert)
	}
	if len(sink.alerts) != 1 {
		t.Fatalf("sink alerts = %d, want 1", len(sink.alerts))
	}
}

func TestOrderFailedUsesDefaultMessage(t *testing.T) {
	sink := &captureSink{}
	monitor := New(sink)

	alert := monitor.OrderFailed(models.OrderResultPayload{OrderID: "order-1"})

	if alert.Message == "" {
		t.Fatal("default failure message is empty")
	}
}

func TestInvalidSystemMessageEmitsMediumAlert(t *testing.T) {
	sink := &captureSink{}
	monitor := New(sink)

	alert := monitor.InvalidSystemMessage(" kafka ", "bad payload")

	if alert.Code != "invalid_system_message" || alert.Severity != "medium" || alert.Source != "kafka" {
		t.Fatalf("alert = %+v", alert)
	}
	if len(sink.alerts) != 1 {
		t.Fatalf("sink alerts = %d, want 1", len(sink.alerts))
	}
}

func TestDeadLetterPublishedEmitsMediumAlert(t *testing.T) {
	sink := &captureSink{}
	monitor := New(sink)

	alert := monitor.DeadLetterPublished("componentbus", "message sent to dlt")

	if alert.Code != "dead_letter_published" || alert.Message != "message sent to dlt" {
		t.Fatalf("alert = %+v", alert)
	}
	if len(sink.alerts) != 1 {
		t.Fatalf("sink alerts = %d, want 1", len(sink.alerts))
	}
}

func TestPriceOfferReceivedAlertsOnMissingSecurityGoals(t *testing.T) {
	sink := &captureSink{}
	monitor := New(sink)

	alerts := monitor.PriceOfferReceived(
		&domain.Order{ID: "order-1", SecurityGoals: []string{"CB1", "CB2"}},
		models.PriceOfferPayload{OrderID: "order-1", ProvidedSecurityGoals: []string{"CB1"}},
	)

	if len(alerts) != 1 {
		t.Fatalf("alerts = %d, want 1", len(alerts))
	}
	if alerts[0].Code != "security_goals_not_covered" {
		t.Fatalf("alert code = %q", alerts[0].Code)
	}
}

func TestPriceOfferReceivedIgnoresCoveredSecurityGoals(t *testing.T) {
	sink := &captureSink{}
	monitor := New(sink)

	alerts := monitor.PriceOfferReceived(
		&domain.Order{ID: "order-1", SecurityGoals: []string{"CB1"}},
		models.PriceOfferPayload{OrderID: "order-1", ProvidedSecurityGoals: []string{"CB1"}},
	)

	if len(alerts) != 0 {
		t.Fatalf("alerts = %d, want 0", len(alerts))
	}
	if len(sink.alerts) != 0 {
		t.Fatalf("sink alerts = %d, want 0", len(sink.alerts))
	}
}

func TestPriceOfferReceivedIgnoresNilOrderAndOrdersWithoutSecurityGoals(t *testing.T) {
	sink := &captureSink{}
	monitor := New(sink)

	if alerts := monitor.PriceOfferReceived(nil, models.PriceOfferPayload{}); len(alerts) != 0 {
		t.Fatalf("nil order alerts = %d, want 0", len(alerts))
	}
	if alerts := monitor.PriceOfferReceived(&domain.Order{ID: "order-1"}, models.PriceOfferPayload{}); len(alerts) != 0 {
		t.Fatalf("no-goals alerts = %d, want 0", len(alerts))
	}
	if len(sink.alerts) != 0 {
		t.Fatalf("sink alerts = %d, want 0", len(sink.alerts))
	}
}
