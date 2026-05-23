package mqtt

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/kirilltahmazidi/aggregator/src/gateway/config"
	"github.com/kirilltahmazidi/aggregator/src/shared/domain"
	"github.com/kirilltahmazidi/aggregator/src/shared/models"
	"github.com/kirilltahmazidi/aggregator/src/shared/store"
)

type fakeToken struct {
	err  error
	done chan struct{}
}

func newFakeToken(err error) *fakeToken {
	done := make(chan struct{})
	close(done)
	return &fakeToken{err: err, done: done}
}

func (f *fakeToken) Wait() bool {
	return true
}

func (f *fakeToken) WaitTimeout(time.Duration) bool {
	return true
}

func (f *fakeToken) Done() <-chan struct{} {
	return f.done
}

func (f *fakeToken) Error() error {
	return f.err
}

type fakeClient struct {
	publishTopic   string
	publishQoS     byte
	publishPayload []byte
	publishErr     error
	subscribeTopic string
	subscribeQoS   byte
	subscribeErr   error
	callback       paho.MessageHandler
}

func (f *fakeClient) IsConnected() bool {
	return true
}

func (f *fakeClient) IsConnectionOpen() bool {
	return true
}

func (f *fakeClient) Connect() paho.Token {
	return newFakeToken(nil)
}

func (f *fakeClient) Disconnect(uint) {}

func (f *fakeClient) Publish(topic string, qos byte, _ bool, payload interface{}) paho.Token {
	f.publishTopic = topic
	f.publishQoS = qos
	switch v := payload.(type) {
	case []byte:
		f.publishPayload = v
	case string:
		f.publishPayload = []byte(v)
	}
	return newFakeToken(f.publishErr)
}

func (f *fakeClient) Subscribe(topic string, qos byte, callback paho.MessageHandler) paho.Token {
	f.subscribeTopic = topic
	f.subscribeQoS = qos
	f.callback = callback
	return newFakeToken(f.subscribeErr)
}

func (f *fakeClient) SubscribeMultiple(map[string]byte, paho.MessageHandler) paho.Token {
	return newFakeToken(nil)
}

func (f *fakeClient) Unsubscribe(...string) paho.Token {
	return newFakeToken(nil)
}

func (f *fakeClient) AddRoute(string, paho.MessageHandler) {}

func (f *fakeClient) OptionsReader() paho.ClientOptionsReader {
	return paho.ClientOptionsReader{}
}

type fakeStore struct {
	offerOrderID    string
	offerOperatorID string
	offerPrice      float64
}

func (f *fakeStore) GetOrder(string) (*domain.Order, bool) {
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

func (f *fakeStore) UpdateOrderStatus(string, domain.OrderStatus) bool {
	return true
}

func (f *fakeStore) RegisterIncident(*domain.Incident) error {
	return nil
}

func TestNewServiceReturnsConnectErrorForInvalidBroker(t *testing.T) {
	_, err := NewService(&config.Config{
		MQTTBroker:   "tcp://%",
		MQTTClientID: "operator-exchange-test",
		MQTTUsername: "user",
		MQTTPassword: "pass",
	}, &fakeStore{})
	if err == nil {
		t.Fatal("expected connect error")
	}
}

func TestPublishOrderPublishesCreateOrderEnvelope(t *testing.T) {
	client := &fakeClient{}
	svc := &Service{
		client: client,
		cfg:    &config.Config{MQTTOperatorTopic: "operator.requests", MQTTQoS: 1},
		store:  &fakeStore{},
	}

	err := svc.PublishOrder(context.Background(), &store.Order{
		ID:            "order-1",
		CustomerID:    "customer-1",
		Description:   "deliver docs",
		Budget:        1000,
		MissionType:   "delivery",
		SecurityGoals: []string{"CB1"},
	})
	if err != nil {
		t.Fatalf("PublishOrder returned error: %v", err)
	}
	if client.publishTopic != "operator.requests" || client.publishQoS != 1 {
		t.Fatalf("published to %q qos=%d", client.publishTopic, client.publishQoS)
	}
	var req models.Request
	if err := json.Unmarshal(client.publishPayload, &req); err != nil {
		t.Fatalf("cannot decode published request: %v", err)
	}
	if req.Action != models.MsgCreateOrder || req.CorrelationID != "order-1" {
		t.Fatalf("published request = %+v", req)
	}
}

func TestPublishConfirmPriceReportsPublishError(t *testing.T) {
	client := &fakeClient{publishErr: errors.New("broker down")}
	svc := &Service{
		client: client,
		cfg:    &config.Config{MQTTOperatorTopic: "operator.requests"},
		store:  &fakeStore{},
	}

	err := svc.PublishConfirmPrice(context.Background(), models.ConfirmPricePayload{
		OrderID:       "order-1",
		OperatorID:    "operator-1",
		AcceptedPrice: 1200,
	})
	if err == nil {
		t.Fatal("expected publish error")
	}
}

func TestRunOperatorConsumerReportsSubscribeError(t *testing.T) {
	svc := &Service{
		client: &fakeClient{subscribeErr: errors.New("subscribe failed")},
		cfg:    &config.Config{MQTTOperatorRespTopic: "operator.responses"},
		store:  &fakeStore{},
	}

	err := svc.RunOperatorConsumer(context.Background())
	if err == nil {
		t.Fatal("expected subscribe error")
	}
}

func TestRunOperatorConsumerReturnsCancelledContext(t *testing.T) {
	client := &fakeClient{}
	svc := &Service{
		client: client,
		cfg:    &config.Config{MQTTOperatorRespTopic: "operator.responses", MQTTQoS: 2},
		store:  &fakeStore{},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := svc.RunOperatorConsumer(ctx); err != context.Canceled {
		t.Fatalf("RunOperatorConsumer error = %v, want context.Canceled", err)
	}
	if client.subscribeTopic != "operator.responses" || client.subscribeQoS != 2 {
		t.Fatalf("subscribed to %q qos=%d", client.subscribeTopic, client.subscribeQoS)
	}
}

func TestProcessOperatorMessageAppliesPriceOffer(t *testing.T) {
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

	svc.processOperatorMessage(data)

	if store.offerOrderID != "order-1" || store.offerOperatorID != "operator-1" || store.offerPrice != 1200 {
		t.Fatalf("stored offer = %s/%s/%v", store.offerOrderID, store.offerOperatorID, store.offerPrice)
	}
}
