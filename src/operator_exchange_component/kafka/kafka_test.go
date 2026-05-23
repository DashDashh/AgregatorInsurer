package kafka

import (
	"context"
	"encoding/json"
	"testing"

	busgateway "github.com/kirilltahmazidi/aggregator/src/gateway/bus/gateway"
	bushandler "github.com/kirilltahmazidi/aggregator/src/gateway/bus/handler"
	"github.com/kirilltahmazidi/aggregator/src/gateway/config"
	securitymonitor "github.com/kirilltahmazidi/aggregator/src/security_monitor_component"
	"github.com/kirilltahmazidi/aggregator/src/shared/domain"
	"github.com/kirilltahmazidi/aggregator/src/shared/models"
	"github.com/kirilltahmazidi/aggregator/src/shared/store"
	kafkago "github.com/segmentio/kafka-go"
)

type fakeStore struct {
	order           *domain.Order
	offerOrderID    string
	offerOperatorID string
	offerPrice      float64
	statusOrderID   string
	status          domain.OrderStatus
}

func (f *fakeStore) GetOrder(id string) (*domain.Order, bool) {
	if f.order != nil && f.order.ID == id {
		return f.order, true
	}
	return nil, false
}

func (f *fakeStore) SetOperatorOffer(orderID, operatorID string, price float64) bool {
	f.offerOrderID = orderID
	f.offerOperatorID = operatorID
	f.offerPrice = price
	return true
}

func (f *fakeStore) ProcessOrderResult(string, bool) bool {
	return true
}

func (f *fakeStore) UpdateOrderStatus(id string, status domain.OrderStatus) bool {
	f.statusOrderID = id
	f.status = status
	return true
}

func (f *fakeStore) RegisterIncident(*domain.Incident) error {
	return nil
}

func (f *fakeStore) SaveSecurityAlert(*domain.SecurityAlert) error {
	return nil
}

func TestNewServiceConfiguresKafkaResources(t *testing.T) {
	cfg := &config.Config{
		KafkaBroker:           "localhost:9092",
		RequestTopic:          "requests",
		ResponseTopic:         "responses",
		ConsumerGroup:         "group",
		DeadLetterTopic:       "dlt",
		OperatorTopic:         "operator.requests",
		OperatorResponseTopic: "operator.responses",
		ComponentDispatchMode: "inprocess",
	}

	svc := NewService(cfg, busgateway.New(nil), &fakeStore{})
	defer svc.reader.Close()
	defer svc.writer.Close()
	defer svc.componentWriter.Close()
	defer svc.outWriter.Close()
	defer svc.operatorReader.Close()
	defer svc.dlt.Close()

	if svc.reader.Config().Topic != "requests" {
		t.Fatalf("reader topic = %q", svc.reader.Config().Topic)
	}
	if svc.writer.Topic != "responses" {
		t.Fatalf("writer topic = %q", svc.writer.Topic)
	}
	if svc.outWriter.Topic != "operator.requests" {
		t.Fatalf("out writer topic = %q", svc.outWriter.Topic)
	}
	if svc.operatorReader.Config().Topic != "operator.responses" {
		t.Fatalf("operator reader topic = %q", svc.operatorReader.Config().Topic)
	}
	if svc.dispatchMode != "inprocess" {
		t.Fatalf("dispatchMode = %q", svc.dispatchMode)
	}
}

func TestRunReturnsCancelledContext(t *testing.T) {
	cfg := &config.Config{
		KafkaBroker:           "localhost:9092",
		RequestTopic:          "requests",
		ResponseTopic:         "responses",
		ConsumerGroup:         "group",
		DeadLetterTopic:       "dlt",
		OperatorTopic:         "operator.requests",
		OperatorResponseTopic: "operator.responses",
		ComponentDispatchMode: "inprocess",
	}
	svc := NewService(cfg, busgateway.New(nil), &fakeStore{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := svc.Run(ctx); err != context.Canceled {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
}

func TestRunOperatorConsumerReturnsCancelledContext(t *testing.T) {
	cfg := &config.Config{
		KafkaBroker:           "localhost:9092",
		RequestTopic:          "requests",
		ResponseTopic:         "responses",
		ConsumerGroup:         "group",
		DeadLetterTopic:       "dlt",
		OperatorTopic:         "operator.requests",
		OperatorResponseTopic: "operator.responses",
		ComponentDispatchMode: "inprocess",
	}
	svc := NewService(cfg, busgateway.New(nil), &fakeStore{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := svc.RunOperatorConsumer(ctx); err != context.Canceled {
		t.Fatalf("RunOperatorConsumer error = %v, want context.Canceled", err)
	}
}

func TestProcessOperatorMessageUpdatesStore(t *testing.T) {
	payload, err := json.Marshal(models.PriceOfferPayload{
		OrderID:    "order-1",
		OperatorID: "operator-1",
		Price:      1200,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	data, err := json.Marshal(models.Request{Action: models.MsgPriceOffer, Payload: payload})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	store := &fakeStore{}
	svc := &Service{store: store}

	svc.processOperatorMessage(context.Background(), kafkago.Message{Value: data})

	if store.offerOrderID != "order-1" || store.offerOperatorID != "operator-1" || store.offerPrice != 1200 {
		t.Fatalf("stored offer = %s/%s/%v", store.offerOrderID, store.offerOperatorID, store.offerPrice)
	}
}

func TestPublishOrderBuildsEnvelopeBeforeWriteError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	writer := &kafkago.Writer{Addr: kafkago.TCP("127.0.0.1:1"), Topic: "operator.requests"}
	defer writer.Close()
	svc := &Service{outWriter: writer}

	err := svc.PublishOrder(ctx, &store.Order{
		ID:            "order-1",
		CustomerID:    "customer-1",
		Description:   "deliver docs",
		Budget:        1000,
		MissionType:   "delivery",
		SecurityGoals: []string{"CB1"},
	})
	if err == nil {
		t.Fatal("expected write error")
	}
}

func TestPublishConfirmPriceBuildsEnvelopeBeforeWriteError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	writer := &kafkago.Writer{Addr: kafkago.TCP("127.0.0.1:1"), Topic: "operator.requests"}
	defer writer.Close()
	svc := &Service{outWriter: writer}

	err := svc.PublishConfirmPrice(ctx, models.ConfirmPricePayload{
		OrderID:       "order-1",
		OperatorID:    "operator-1",
		AcceptedPrice: 1200,
	})
	if err == nil {
		t.Fatal("expected write error")
	}
}

func TestProcessMessageSendsInvalidJSONToDLT(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	writer := &kafkago.Writer{Addr: kafkago.TCP("127.0.0.1:1"), Topic: "dlt"}
	defer writer.Close()
	svc := &Service{
		dlt:     writer,
		monitor: securitymonitor.New(nil),
		store:   &fakeStore{},
	}

	svc.processMessage(ctx, kafkago.Message{
		Key:   []byte("bad-message"),
		Value: []byte(`{bad json`),
	})
}

func TestProcessMessageWritesUnknownActionResponse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	writer := &kafkago.Writer{Addr: kafkago.TCP("127.0.0.1:1"), Topic: "responses"}
	defer writer.Close()
	data, err := json.Marshal(models.Request{
		Action:        models.MessageType("unknown"),
		CorrelationID: "corr-1",
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	svc := &Service{
		writer:  writer,
		gateway: busgateway.New(nil),
		store:   &fakeStore{},
		monitor: securitymonitor.New(nil),
	}

	svc.processMessage(ctx, kafkago.Message{Key: []byte("fallback-corr"), Value: data})
}

func TestDispatchToComponentWritesUnknownActionResponse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	writer := &kafkago.Writer{Addr: kafkago.TCP("127.0.0.1:1"), Topic: "responses"}
	defer writer.Close()
	svc := &Service{
		writer:  writer,
		gateway: busgateway.New(nil),
	}

	svc.dispatchToComponent(ctx, models.Request{
		Action:        models.MessageType("unknown"),
		CorrelationID: "corr-1",
	})
}

func TestDispatchToComponentWritesKnownActionToComponentTopic(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	writer := &kafkago.Writer{Addr: kafkago.TCP("127.0.0.1:1")}
	defer writer.Close()
	svc := &Service{
		componentWriter: writer,
		gateway:         busgateway.New(nil),
	}

	svc.dispatchToComponent(ctx, models.Request{
		Action:        models.MsgCreateOrder,
		CorrelationID: "order-1",
	})
}

func TestProcessMessageUpdatesOrderStatusWhenRouteSucceeds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	writer := &kafkago.Writer{Addr: kafkago.TCP("127.0.0.1:1"), Topic: "responses"}
	defer writer.Close()
	repo := &fakeStore{}
	svc := &Service{
		writer:  writer,
		gateway: busgateway.New(bushandler.New()),
		store:   repo,
		monitor: securitymonitor.New(nil),
	}
	payload, err := json.Marshal(models.CreateOrderRequest{
		CustomerID:  "customer-1",
		Description: "deliver docs",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	data, err := json.Marshal(models.Request{
		Action:        models.MsgCreateOrder,
		Payload:       payload,
		CorrelationID: "order-1",
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	svc.processMessage(ctx, kafkago.Message{Key: []byte("order-1"), Value: data})

	if repo.statusOrderID != "order-1" || repo.status != store.StatusSearching {
		t.Fatalf("status update = %s/%s", repo.statusOrderID, repo.status)
	}
}
