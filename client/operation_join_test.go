package client

import (
	"strings"
	"testing"

	"github.com/ao-data/albiondata-client/internal/dashboard"
	"github.com/ao-data/albiondata-client/log"
	"github.com/sirupsen/logrus"
)

type captureHook struct{ lines []string }

func (h *captureHook) Levels() []logrus.Level { return []logrus.Level{logrus.InfoLevel} }
func (h *captureHook) Fire(e *logrus.Entry) error {
	h.lines = append(h.lines, e.Message)
	return nil
}

// decodeResponse treats unrecognised responses that contain a location as a
// join, so a "join" can arrive without any player details.
func TestJoinResponse_WithoutPlayerKeepsKnownPlayer(t *testing.T) {
	hook := &captureHook{}
	log.AddHook(hook)

	state := &albionState{}
	operationJoinResponse{CharacterID: "id-1", CharacterName: "Stanx", Location: "2000"}.Process(state)
	hook.lines = nil
	operationJoinResponse{Location: "2301"}.Process(state)

	if state.CharacterId != "id-1" || state.CharacterName != "Stanx" {
		t.Errorf("player = %q/%q, want the known player kept", state.CharacterId, state.CharacterName)
	}
	if got := dashboard.GetStatus().PlayerName; got != "Stanx" {
		t.Errorf("dashboard PlayerName = %q, want Stanx", got)
	}
	want := "Updating player location to Bridgewatch Portal (2301)."
	if got := strings.Join(hook.lines, "\n"); got != want {
		t.Errorf("logged %q, want only %q", got, want)
	}
}

func TestJoinResponse_SwitchingCharacterUpdatesPlayer(t *testing.T) {
	state := &albionState{CharacterId: "id-1", CharacterName: "Stanx"}
	operationJoinResponse{CharacterID: "id-2", CharacterName: "Other", Location: "2000"}.Process(state)

	if state.CharacterId != "id-2" || state.CharacterName != "Other" {
		t.Errorf("player = %q/%q, want id-2/Other", state.CharacterId, state.CharacterName)
	}
	if got := dashboard.GetStatus().PlayerName; got != "Other" {
		t.Errorf("dashboard PlayerName = %q, want Other", got)
	}
}
