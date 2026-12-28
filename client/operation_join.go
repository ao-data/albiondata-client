package client

import (
	"github.com/ao-data/albiondata-client/internal/dashboard"
	"github.com/ao-data/albiondata-client/internal/locations"
	"github.com/ao-data/albiondata-client/lib"
	"github.com/ao-data/albiondata-client/log"
)

type operationJoinResponse struct {
	CharacterID   lib.CharacterID `mapstructure:"1"`
	CharacterName string          `mapstructure:"2"`
	Location      string          `mapstructure:"8"`
	GuildID       lib.CharacterID `mapstructure:"56"`
	GuildName     string          `mapstructure:"58"`
}

//CharacterPartsJSON string          `mapstructure:"6"`
//Edition            string          `mapstructure:"38"`

func (op operationJoinResponse) Process(state *albionState) {
	log.Debugf("Got JoinResponse operation...")

	// Reset the AODataServerID here. This leads to a fresh execution
	// of SetServerID() incase the player switched servers
	state.AODataServerID = 0

	location := normalizeLocationID(op.Location)
	if location != "" {
		log.Infof("Updating player location to %v.", locations.Describe(location))
		state.LocationId = location
	} else {
		log.Debugf("Ignoring implausible join location value: %q", op.Location)
	}

	// decodeResponse also treats unrecognised responses that contain a
	// location as a join. Those carry no player details, so keep the player
	// we already know instead of blanking it.
	if op.CharacterID != "" {
		if state.CharacterId != op.CharacterID {
			log.Infof("Updating player ID to %v.", op.CharacterID)
		}
		state.CharacterId = op.CharacterID
	}

	if op.CharacterName != "" {
		if state.CharacterName != op.CharacterName {
			log.Infof("Updating player to %v.", op.CharacterName)
		}
		state.CharacterName = op.CharacterName
		dashboard.SetPlayerName(op.CharacterName)
	}
}
