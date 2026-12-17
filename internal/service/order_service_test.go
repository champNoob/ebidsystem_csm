package service

import (
	"context"
	"errors"
	"testing"

	"ebidsystem_csm/internal/apperror"
	"ebidsystem_csm/internal/model"
)

func TestCreateOrderRejectsMarketBeforePersistence(t *testing.T) {
	s := &OrderService{}
	err := s.CreateOrder(
		context.Background(), 1, model.UserRoleClient, "AAPL",
		model.OrderTypeMarket, model.OrderSideBuy, nil, 1,
	)
	if !errors.Is(err, apperror.ErrOrderInvalidType) {
		t.Fatalf("expected invalid order type, got %v", err)
	}
}
