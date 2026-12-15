package client

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/ao-data/albiondata-client/internal/dashboard"
	"github.com/ao-data/albiondata-client/lib"
	"github.com/ao-data/albiondata-client/log"
	uuid "github.com/nu7hatch/gouuid"
)

type operationAuctionGetOffers struct {
	Category         string   `mapstructure:"1"`
	SubCategory      string   `mapstructure:"2"`
	Quality          string   `mapstructure:"5"`
	Enchantment      uint32   `mapstructure:"6"`
	EnchantmentLevel string   `mapstructure:"10"`
	ItemIds          []uint16 `mapstructure:"8"`
	MaxResults       uint32   `mapstructure:"12"`
	IsAscendingOrder bool     `mapstructure:"14"`
}

func (op operationAuctionGetOffers) Process(state *albionState) {
	log.Debug("Got AuctionGetOffers operation...")
	state.RecordMarketDataRequest(time.Now())
}

type operationAuctionGetOffersResponse struct {
	MarketOrders []string `mapstructure:"0"`
}

func (op operationAuctionGetOffersResponse) Process(state *albionState) {
	log.Debug("Got response to AuctionGetOffers operation...")

	if !state.IsValidLocation() {
		return
	}

	orders := parseMarketOrders(op.MarketOrders, state.LocationId)

	if len(orders) < 1 {
		return
	}

	// A response that decoded into real orders is live proof market data
	// isn't encrypted right now.
	dashboard.SetEncryptionStatus(dashboard.EncryptionClear)

	upload := lib.MarketUpload{
		Orders: orders,
	}

	identifier, _ := uuid.NewV4()
	log.Infof("Sending %d live market sell orders to ingest (Identifier: %s)", len(orders), identifier)
	sendMsgToPublicUploaders(upload, lib.NatsMarketOrdersIngest, state, identifier.String(), len(orders))
}

// parseMarketOrders converts the raw JSON market orders of an
// AuctionGetOffers response into MarketOrders. If any entry isn't valid
// JSON, the whole response is dropped: every response carrying a string
// array is routed here regardless of its real operation (see
// listener.onResponse), so a non-JSON entry means this likely isn't
// market data at all and none of it should be uploaded.
func parseMarketOrders(rawOrders []string, locationID string) []*lib.MarketOrder {
	var orders []*lib.MarketOrder

	for _, v := range rawOrders {
		// Unmarshal market order data to map
		var marketOrder map[string]interface{}
		err2 := json.Unmarshal([]byte(v), &marketOrder)
		if err2 != nil {
			log.Errorf("Ignoring response of %d market orders, an entry is not valid JSON: %v", len(rawOrders), err2)
			log.Debugf("Invalid market order starts with: %.40q", v)
			return nil
		}

		// Pull the location
		location, _ := marketOrder["LocationId"].(string)

		// if the location has @, it is either a rest or smugglers den
		if strings.Contains(location, "@") {

			// Set the location in the market order
			marketOrder["LocationId"] = location

			// Marshal the map back to json
			newJson, _ := json.Marshal(marketOrder)

			// Set the new json back to the market order
			v = string(newJson)
		}

		order := &lib.MarketOrder{}

		err := json.Unmarshal([]byte(v), order)
		if err != nil {
			log.Errorf("Problem converting market order to internal struct: %v", err)
		}

		// Set the location only if its string(nil). Smugglers Dens pull locations directly from the market data (above)
		// while the orignal cities have a null location ID and is pulled from the client state.
		if order.LocationID == "" {
			order.LocationID = locationID
		}

		orders = append(orders, order)
	}

	return orders
}
