package client

import (
	"testing"
)

func TestParseMarketOrders_KeepsValidOrdersInOrder(t *testing.T) {
	raw := []string{
		`{"Id":1,"ItemTypeId":"T4_BAG","LocationId":null,"UnitPriceSilver":10000,"Amount":1,"AuctionType":"offer"}`,
		`{"Id":2,"ItemTypeId":"T5_BAG","LocationId":null,"UnitPriceSilver":20000,"Amount":2,"AuctionType":"offer"}`,
	}

	orders := parseMarketOrders(raw, "3003")

	if len(orders) != 2 {
		t.Fatalf("expected the 2 valid orders to be kept, got %d", len(orders))
	}
	if orders[0].ID != 1 || orders[1].ID != 2 {
		t.Fatalf("expected valid orders to keep their order (1, 2), got (%d, %d)", orders[0].ID, orders[1].ID)
	}
}

func TestParseMarketOrders_InvalidEntryDropsWholeResponse(t *testing.T) {
	raw := []string{
		`{"Id":1,"ItemTypeId":"T4_BAG","LocationId":null,"UnitPriceSilver":10000,"Amount":1,"AuctionType":"offer"}`,
		"Bxyz",
		`{"Id":2,"ItemTypeId":"T5_BAG","LocationId":null,"UnitPriceSilver":20000,"Amount":2,"AuctionType":"offer"}`,
	}

	orders := parseMarketOrders(raw, "3003")

	if len(orders) != 0 {
		t.Fatalf("expected a response with a non-JSON entry to be dropped entirely, got %d orders", len(orders))
	}
}

func TestParseMarketOrders_AllInvalidReturnsEmpty(t *testing.T) {
	raw := []string{"Bxyz", "", "not json"}

	orders := parseMarketOrders(raw, "3003")

	if len(orders) != 0 {
		t.Fatalf("expected no orders when every entry is invalid, got %d", len(orders))
	}
}

func TestParseMarketOrders_MissingLocationUsesStateLocation(t *testing.T) {
	raw := []string{`{"Id":1,"ItemTypeId":"T4_BAG","LocationId":null}`}

	orders := parseMarketOrders(raw, "3003")

	if len(orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(orders))
	}
	if orders[0].LocationID != "3003" {
		t.Fatalf("expected order without LocationId to use the state location 3003, got %q", orders[0].LocationID)
	}
}

func TestParseMarketOrders_PreservesLocationWithAt(t *testing.T) {
	raw := []string{`{"Id":1,"ItemTypeId":"T4_BAG","LocationId":"4002@1"}`}

	orders := parseMarketOrders(raw, "3003")

	if len(orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(orders))
	}
	if orders[0].LocationID != "4002@1" {
		t.Fatalf("expected LocationId containing @ to be preserved, got %q", orders[0].LocationID)
	}
}
