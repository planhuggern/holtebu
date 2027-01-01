package osloconquest_test

import (
	"testing"
	//. "holtebu-server/osloconquest"
)

func TestChooseStartCheckpoint(t *testing.T) {
	client := fixtureClientWithFullRoom(t)

	body := `{
		"playerId": "player-1",
		"checkpointTerritoryId": "lørenskog_cp"
	}`

	room := client.postRoom(
		"/rooms/oslo-1/setup",
		body)

	if room.ActivePlayerID == nil {
		t.Fatal("expected active player ID to be set")
	}

	if *room.ActivePlayerID != "player-1" {
		t.Fatal("expected player-1 to remain active")
	}

	if room.Players[0].Position == nil {
		t.Fatalf("expected player position to be set")
	}

	if *room.Players[0].Position != "lørenskog_cp" {
		t.Fatalf("expected start checkpoint to be %s; got %s", "lørenskog_cp", *room.Players[0].Position)
	}

}
