package orders_component

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kirilltahmazidi/aggregator/src/shared/domain"
	"github.com/kirilltahmazidi/aggregator/src/shared/models"
)

type fakeStore struct {
	customer *domain.Customer
	order    *domain.Order
	drone    *domain.Drone
	operator *domain.Operator
	saveErr  error
}

func (f *fakeStore) GetCustomer(id string) (*domain.Customer, bool) {
	if f.customer != nil && f.customer.ID == id {
		return f.customer, true
	}
	return nil, false
}

func (f *fakeStore) SaveOrder(o *domain.Order) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.order = o
	return nil
}

func (f *fakeStore) GetOrder(id string) (*domain.Order, bool) {
	if f.order != nil && f.order.ID == id {
		return f.order, true
	}
	return nil, false
}

func (f *fakeStore) ListOrders() []*domain.Order {
	if f.order == nil {
		return nil
	}
	return []*domain.Order{f.order}
}

func (f *fakeStore) ListOrdersByCustomer(customerID string) []*domain.Order {
	if f.order != nil && f.order.CustomerID == customerID {
		return []*domain.Order{f.order}
	}
	return nil
}

func (f *fakeStore) UpdateOrderStatus(id string, status domain.OrderStatus) bool {
	if f.order != nil && f.order.ID == id {
		f.order.Status = status
		return true
	}
	return false
}

func (f *fakeStore) FindExecutorDrone([]string) (*domain.Drone, *domain.Operator, bool) {
	if f.drone == nil || f.operator == nil {
		return nil, nil, false
	}
	return f.drone, f.operator, true
}

func TestHandleCreateOrder(t *testing.T) {
	payload, err := json.Marshal(models.CreateOrderRequest{
		CustomerID:  "customer-1",
		Description: "deliver docs",
		Budget:      1200,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewHandler().Handle(models.Request{
		Action:        models.MsgCreateOrder,
		Payload:       payload,
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept create_order")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
	if resp.CorrelationID != "corr-1" {
		t.Fatalf("CorrelationID = %q, want corr-1", resp.CorrelationID)
	}
}

func TestHandleSelectExecutor(t *testing.T) {
	payload, err := json.Marshal(models.SelectExecutorRequest{
		OrderID:    "order-1",
		OperatorID: "operator-1",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewHandler().Handle(models.Request{
		Action:        models.MsgSelectExecutor,
		Payload:       payload,
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept select_executor")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}

	body, ok := resp.Payload.(models.SelectExecutorResponse)
	if !ok {
		t.Fatalf("payload type = %T, want SelectExecutorResponse", resp.Payload)
	}
	if body.OrderID != "order-1" || body.OperatorID != "operator-1" || body.Status != "executor_selected" {
		t.Fatalf("unexpected payload: %+v", body)
	}
}

func TestHandleAutoSearchExecutor(t *testing.T) {
	payload, err := json.Marshal(models.AutoSearchExecutorRequest{
		OrderID:   "order-1",
		MaxBudget: 1000,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewHandler().Handle(models.Request{
		Action:        models.MsgAutoSearchExecutor,
		Payload:       payload,
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept auto_search_executor")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}

	body, ok := resp.Payload.(models.AutoSearchExecutorResponse)
	if !ok {
		t.Fatalf("payload type = %T, want AutoSearchExecutorResponse", resp.Payload)
	}
	if body.OrderID != "order-1" || len(body.Candidates) != 2 {
		t.Fatalf("unexpected payload: %+v", body)
	}
}

func TestHandleAutoSearchExecutorSelectsMatchingDrone(t *testing.T) {
	payload, err := json.Marshal(models.AutoSearchExecutorRequest{OrderID: "order-1"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	store := &fakeStore{
		order: &domain.Order{ID: "order-1", SecurityGoals: []string{"CB1", "CB2"}},
		drone: &domain.Drone{
			ID:            "drone-1",
			OperatorID:    "operator-1",
			Name:          "Drone Alpha",
			SecurityGoals: []string{"CB1", "CB2", "CB3"},
			Status:        "available",
			CreatedAt:     time.Now().UTC(),
		},
		operator: &domain.Operator{ID: "operator-1", Name: "Operator Alpha"},
	}

	resp, ok := NewStoreHandler(store).Handle(models.Request{
		Action:        models.MsgAutoSearchExecutor,
		Payload:       payload,
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept auto_search_executor")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
	body, ok := resp.Payload.(models.AutoSearchExecutorResponse)
	if !ok {
		t.Fatalf("payload type = %T, want AutoSearchExecutorResponse", resp.Payload)
	}
	if body.Selected == nil || body.Selected.DroneID != "drone-1" || body.Selected.OperatorID != "operator-1" {
		t.Fatalf("unexpected selected candidate: %+v", body.Selected)
	}
}

func TestHandleAutoSearchExecutorFailsWhenNoDroneMatches(t *testing.T) {
	payload, err := json.Marshal(models.AutoSearchExecutorRequest{OrderID: "order-1"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeStore{order: &domain.Order{ID: "order-1"}}).Handle(models.Request{
		Action:        models.MsgAutoSearchExecutor,
		Payload:       payload,
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept auto_search_executor")
	}
	if resp.Success {
		t.Fatalf("expected no matching drone to fail: %+v", resp)
	}
}

func TestHandleCreateOrderRejectsInvalidPayload(t *testing.T) {
	resp, ok := NewHandler().Handle(models.Request{
		Action:        models.MsgCreateOrder,
		Payload:       []byte(`{bad json`),
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept create_order")
	}
	if resp.Success {
		t.Fatalf("expected invalid payload to fail: %+v", resp)
	}
}

func TestHandleCreateOrderPersistsOrderWithDefaults(t *testing.T) {
	payload, err := json.Marshal(models.CreateOrderRequest{
		CustomerID:    "customer-1",
		Description:   "inspect route",
		Budget:        750,
		SecurityGoals: []string{"CB1"},
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	store := &fakeStore{customer: &domain.Customer{ID: "customer-1"}}

	resp, ok := NewStoreHandler(store).Handle(models.Request{
		Action:        models.MsgCreateOrder,
		Payload:       payload,
		CorrelationID: "order-corr",
	})
	if !ok {
		t.Fatal("Handle did not accept create_order")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
	if store.order == nil {
		t.Fatal("order was not saved")
	}
	if store.order.ID != "order-corr" || store.order.Status != domain.StatusSearching || store.order.MissionType != "delivery" {
		t.Fatalf("saved order has unexpected defaults: %+v", store.order)
	}
	body, ok := resp.Payload.(models.CreateOrderResponse)
	if !ok {
		t.Fatalf("payload type = %T, want CreateOrderResponse", resp.Payload)
	}
	if body.OrderID != "order-corr" || body.Status != string(domain.StatusSearching) {
		t.Fatalf("unexpected response payload: %+v", body)
	}
}

func TestHandleCreateOrderRejectsMissingFieldsWithStore(t *testing.T) {
	payload, err := json.Marshal(models.CreateOrderRequest{CustomerID: "customer-1"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeStore{customer: &domain.Customer{ID: "customer-1"}}).Handle(models.Request{
		Action:  models.MsgCreateOrder,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept create_order")
	}
	if resp.Success {
		t.Fatalf("expected missing fields to fail: %+v", resp)
	}
}

func TestHandleCreateOrderRejectsUnknownCustomer(t *testing.T) {
	payload, err := json.Marshal(models.CreateOrderRequest{
		CustomerID:  "missing",
		Description: "inspect route",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeStore{}).Handle(models.Request{
		Action:  models.MsgCreateOrder,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept create_order")
	}
	if resp.Success {
		t.Fatalf("expected unknown customer to fail: %+v", resp)
	}
}

func TestHandleCreateOrderReportsSaveError(t *testing.T) {
	payload, err := json.Marshal(models.CreateOrderRequest{
		CustomerID:  "customer-1",
		Description: "inspect route",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeStore{
		customer: &domain.Customer{ID: "customer-1"},
		saveErr:  errors.New("db down"),
	}).Handle(models.Request{
		Action:  models.MsgCreateOrder,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept create_order")
	}
	if resp.Success {
		t.Fatalf("expected save error to fail: %+v", resp)
	}
}

func TestHandleSelectExecutorRejectsMissingFieldsWithStore(t *testing.T) {
	payload, err := json.Marshal(models.SelectExecutorRequest{OrderID: "order-1"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeStore{order: &domain.Order{ID: "order-1"}}).Handle(models.Request{
		Action:  models.MsgSelectExecutor,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept select_executor")
	}
	if resp.Success {
		t.Fatalf("expected missing operator to fail: %+v", resp)
	}
}

func TestHandleSelectExecutorRejectsUnknownOrderWithStore(t *testing.T) {
	payload, err := json.Marshal(models.SelectExecutorRequest{OrderID: "missing", OperatorID: "operator-1"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeStore{}).Handle(models.Request{
		Action:  models.MsgSelectExecutor,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept select_executor")
	}
	if resp.Success {
		t.Fatalf("expected unknown order to fail: %+v", resp)
	}
}

func TestHandleAutoSearchExecutorRejectsUnknownOrder(t *testing.T) {
	payload, err := json.Marshal(models.AutoSearchExecutorRequest{OrderID: "missing"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeStore{}).Handle(models.Request{
		Action:  models.MsgAutoSearchExecutor,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept auto_search_executor")
	}
	if resp.Success {
		t.Fatalf("expected unknown order to fail: %+v", resp)
	}
}

func TestCoverageScore(t *testing.T) {
	if got := coverageScore(nil, []string{"CB1"}); got != 1 {
		t.Fatalf("coverageScore with no requirements = %v, want 1", got)
	}
	if got := coverageScore([]string{"CB1", "CB2"}, []string{"CB2", "CB3"}); got != 0.5 {
		t.Fatalf("coverageScore partial match = %v, want 0.5", got)
	}
}

func TestHandleRejectsUnknownAction(t *testing.T) {
	_, ok := NewHandler().Handle(models.Request{Action: models.MessageType("unknown")})
	if ok {
		t.Fatal("Handle accepted an unknown action")
	}
}

func TestHandles(t *testing.T) {
	if !Handles(models.MsgCreateOrder) || !Handles(models.MsgSelectExecutor) || !Handles(models.MsgAutoSearchExecutor) {
		t.Fatal("Handles rejected orders actions")
	}
	if Handles(models.MsgRegisterCustomer) {
		t.Fatal("Handles accepted non-orders action")
	}
}
