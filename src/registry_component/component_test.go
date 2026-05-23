package registry_component

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/kirilltahmazidi/aggregator/src/shared/domain"
	"github.com/kirilltahmazidi/aggregator/src/shared/models"
)

type fakeRegistryStore struct {
	customer *domain.Customer
	operator *domain.Operator
	drone    *domain.Drone
	saveErr  error
}

func (f *fakeRegistryStore) SaveCustomer(c *domain.Customer) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.customer = c
	return nil
}

func (f *fakeRegistryStore) GetCustomer(id string) (*domain.Customer, bool) {
	if f.customer != nil && f.customer.ID == id {
		return f.customer, true
	}
	return nil, false
}

func (f *fakeRegistryStore) GetCustomerByEmail(email string) (*domain.Customer, bool) {
	if f.customer != nil && f.customer.Email == email {
		return f.customer, true
	}
	return nil, false
}

func (f *fakeRegistryStore) SetCustomerPasswordHash(id, passwordHash string) bool {
	if f.customer != nil && f.customer.ID == id {
		f.customer.PasswordHash = passwordHash
		return true
	}
	return false
}

func (f *fakeRegistryStore) SaveOperator(op *domain.Operator) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.operator = op
	return nil
}

func (f *fakeRegistryStore) GetOperator(id string) (*domain.Operator, bool) {
	if f.operator != nil && f.operator.ID == id {
		return f.operator, true
	}
	return nil, false
}

func (f *fakeRegistryStore) GetOperatorByEmail(email string) (*domain.Operator, bool) {
	if f.operator != nil && f.operator.Email == email {
		return f.operator, true
	}
	return nil, false
}

func (f *fakeRegistryStore) SetOperatorPasswordHash(id, passwordHash string) bool {
	if f.operator != nil && f.operator.ID == id {
		f.operator.PasswordHash = passwordHash
		return true
	}
	return false
}

func (f *fakeRegistryStore) SaveDrone(drone *domain.Drone) error {
	f.drone = drone
	return nil
}

func (f *fakeRegistryStore) ListDronesByOperator(operatorID string) []*domain.Drone {
	if f.drone != nil && f.drone.OperatorID == operatorID {
		return []*domain.Drone{f.drone}
	}
	return nil
}

func TestHandleRegisterCustomer(t *testing.T) {
	payload, err := json.Marshal(models.RegisterCustomerRequest{
		Name:  "Ivan",
		Email: "ivan@example.com",
		Phone: "+79001234567",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewHandler().Handle(models.Request{
		Action:        models.MsgRegisterCustomer,
		Payload:       payload,
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept register_customer")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
}

func TestHandleRegisterCustomerPersistsWithPasswordHash(t *testing.T) {
	payload, err := json.Marshal(models.RegisterCustomerRequest{
		Name:     "Ivan",
		Email:    "ivan@example.com",
		Phone:    "+79001234567",
		Password: "strongpass123",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	store := &fakeRegistryStore{}

	resp, ok := NewStoreHandler(store).Handle(models.Request{
		Action:  models.MsgRegisterCustomer,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept register_customer")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
	if store.customer == nil {
		t.Fatal("customer was not saved")
	}
	if store.customer.PasswordHash == "" || store.customer.PasswordHash == "strongpass123" {
		t.Fatalf("password was not hashed: %+v", store.customer)
	}
}

func TestHandleRegisterCustomerReturnsExisting(t *testing.T) {
	payload, err := json.Marshal(models.RegisterCustomerRequest{
		Name:  "Ivan",
		Email: "ivan@example.com",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeRegistryStore{
		customer: &domain.Customer{ID: "customer-1", Name: "Ivan", Email: "ivan@example.com"},
	}).Handle(models.Request{
		Action:  models.MsgRegisterCustomer,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept register_customer")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
	body, ok := resp.Payload.(models.RegisterCustomerResponse)
	if !ok {
		t.Fatalf("payload type = %T, want RegisterCustomerResponse", resp.Payload)
	}
	if body.CustomerID != "customer-1" {
		t.Fatalf("customer_id = %q, want customer-1", body.CustomerID)
	}
}

func TestHandleRegisterCustomerRejectsMissingFieldsWithStore(t *testing.T) {
	payload, err := json.Marshal(models.RegisterCustomerRequest{Email: "ivan@example.com"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeRegistryStore{}).Handle(models.Request{
		Action:  models.MsgRegisterCustomer,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept register_customer")
	}
	if resp.Success {
		t.Fatalf("expected missing fields to fail: %+v", resp)
	}
}

func TestHandleRegisterCustomerReportsSaveError(t *testing.T) {
	payload, err := json.Marshal(models.RegisterCustomerRequest{Name: "Ivan", Email: "ivan@example.com"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeRegistryStore{saveErr: errors.New("db down")}).Handle(models.Request{
		Action:  models.MsgRegisterCustomer,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept register_customer")
	}
	if resp.Success {
		t.Fatalf("expected save error to fail: %+v", resp)
	}
}

func TestHandleRegisterCustomerRejectsInvalidPayload(t *testing.T) {
	resp, ok := NewHandler().Handle(models.Request{
		Action:        models.MsgRegisterCustomer,
		Payload:       []byte(`{bad json`),
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept register_customer")
	}
	if resp.Success {
		t.Fatalf("expected invalid payload to fail: %+v", resp)
	}
}

func TestHandleRegisterOperator(t *testing.T) {
	payload, err := json.Marshal(models.RegisterOperatorRequest{
		Name:    "Operator",
		License: "LIC-1",
		Email:   "op@example.com",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewHandler().Handle(models.Request{
		Action:        models.MsgRegisterOperator,
		Payload:       payload,
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept register_operator")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
}

func TestHandleRegisterOperatorPersistsWithPasswordHash(t *testing.T) {
	payload, err := json.Marshal(models.RegisterOperatorRequest{
		Name:     "Operator",
		License:  "LIC-1",
		Email:    "op@example.com",
		Password: "strongpass123",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	store := &fakeRegistryStore{}

	resp, ok := NewStoreHandler(store).Handle(models.Request{
		Action:  models.MsgRegisterOperator,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept register_operator")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
	if store.operator == nil {
		t.Fatal("operator was not saved")
	}
	if store.operator.PasswordHash == "" || store.operator.PasswordHash == "strongpass123" {
		t.Fatalf("password was not hashed: %+v", store.operator)
	}
}

func TestHandleRegisterOperatorReturnsExisting(t *testing.T) {
	payload, err := json.Marshal(models.RegisterOperatorRequest{
		Name:    "Operator",
		License: "LIC-1",
		Email:   "op@example.com",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeRegistryStore{
		operator: &domain.Operator{ID: "operator-1", Name: "Operator", Email: "op@example.com"},
	}).Handle(models.Request{
		Action:  models.MsgRegisterOperator,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept register_operator")
	}
	if !resp.Success {
		t.Fatalf("response failed: %+v", resp)
	}
	body, ok := resp.Payload.(models.RegisterOperatorResponse)
	if !ok {
		t.Fatalf("payload type = %T, want RegisterOperatorResponse", resp.Payload)
	}
	if body.OperatorID != "operator-1" {
		t.Fatalf("operator_id = %q, want operator-1", body.OperatorID)
	}
}

func TestHandleRegisterOperatorRejectsMissingFieldsWithStore(t *testing.T) {
	payload, err := json.Marshal(models.RegisterOperatorRequest{Name: "Operator", Email: "op@example.com"})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeRegistryStore{}).Handle(models.Request{
		Action:  models.MsgRegisterOperator,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept register_operator")
	}
	if resp.Success {
		t.Fatalf("expected missing fields to fail: %+v", resp)
	}
}

func TestHandleRegisterOperatorReportsSaveError(t *testing.T) {
	payload, err := json.Marshal(models.RegisterOperatorRequest{
		Name:    "Operator",
		License: "LIC-1",
		Email:   "op@example.com",
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	resp, ok := NewStoreHandler(&fakeRegistryStore{saveErr: errors.New("db down")}).Handle(models.Request{
		Action:  models.MsgRegisterOperator,
		Payload: payload,
	})
	if !ok {
		t.Fatal("Handle did not accept register_operator")
	}
	if resp.Success {
		t.Fatalf("expected save error to fail: %+v", resp)
	}
}

func TestHandleRegisterOperatorRejectsInvalidPayload(t *testing.T) {
	resp, ok := NewHandler().Handle(models.Request{
		Action:        models.MsgRegisterOperator,
		Payload:       []byte(`{bad json`),
		CorrelationID: "corr-1",
	})
	if !ok {
		t.Fatal("Handle did not accept register_operator")
	}
	if resp.Success {
		t.Fatalf("expected invalid payload to fail: %+v", resp)
	}
}

func TestHandles(t *testing.T) {
	if !Handles(models.MsgRegisterCustomer) || !Handles(models.MsgRegisterOperator) {
		t.Fatal("Handles rejected registry actions")
	}
	if Handles(models.MsgCreateOrder) {
		t.Fatal("Handles accepted non-registry action")
	}
}
