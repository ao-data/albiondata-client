package client

import (
	"testing"
	"time"
)

func routeStringArray(params map[byte]interface{}) operation {
	r := newRouter()
	l := newListener(r)
	l.onResponse(1, 0, "", params)
	select {
	case op := <-r.newOperation:
		return op
	case <-time.After(50 * time.Millisecond):
		return nil
	}
}

func TestOnResponse_StringArrayFromNonMarketOperationIsNotMarketData(t *testing.T) {
	op := routeStringArray(map[byte]interface{}{0: []string{"Bxyz"}, 253: int16(opAuctionGetFinishedAuctions)})
	if op != nil {
		t.Fatalf("non-market string array was routed to %T, want it ignored", op)
	}
}

func TestOnResponse_MarketStringArraysReachOffersHandler(t *testing.T) {
	for _, code := range []OperationType{opAuctionGetOffers, opAuctionGetRequests, opAuctionBuyOffer} {
		op := routeStringArray(map[byte]interface{}{0: []string{"{}"}, 253: int16(code)})
		if _, ok := op.(*operationAuctionGetOffersResponse); !ok {
			t.Errorf("%v routed to %T, want *operationAuctionGetOffersResponse", code, op)
		}
	}
}

func TestAuctionGetOffersResponse_NonJSONEntryDoesNotExit(t *testing.T) {
	op := operationAuctionGetOffersResponse{MarketOrders: []string{"Bxyz"}}
	op.Process(&albionState{LocationId: "2301"})
}
