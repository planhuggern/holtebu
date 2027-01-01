package osloconquest_test

import (
	"net/http"
	"reflect"
	"testing"

	. "holtebu-server/osloconquest"
)

func TestChooseStartCheckpoint(t *testing.T) {
	room := fixtureFullRoom(t)
	room.RoomID = "oslo-1"

	client := newTestClient(t, NewRoomStore(room))

	body := `{
		"playerId": "player-1",
		"checkpointTerritoryId": "lørenskog_cp"
	}`

	roomResp := client.postRoom(
		"/rooms/oslo-1/setup",
		body)

	if roomResp.ActivePlayerID == nil {
		t.Fatal("expected active player ID to be set")
	}

	if *roomResp.ActivePlayerID != "player-1" {
		t.Fatal("expected player-1 to remain active")
	}

	if roomResp.Players[0].Position == nil {
		t.Fatalf("expected player position to be set")
	}

	if *roomResp.Players[0].Position != "lørenskog_cp" {
		t.Fatalf("expected start checkpoint to be %s; got %s", "lørenskog_cp", *roomResp.Players[0].Position)
	}

}

func TestChooseStartCheckpointNotActivePlayer(t *testing.T) {
	room := fixtureFullRoom(t)
	room.RoomID = "oslo-1"

	client := newTestClient(t, NewRoomStore(room))

	body := `{
		"playerId": "player-2",
		"checkpointTerritoryId": "lørenskog_cp"
	}`

	before := client.getRoom("oslo-1")
	client.postErr(
		"/rooms/oslo-1/setup",
		body,
		http.StatusConflict,
	)

	after := client.getRoom("oslo-1")

	// MMake sure room and after are the same, i.e., no changes were made due to the conflict
	if !reflect.DeepEqual(before, after) {
		t.Fatal("room state changed after rejected action")
	}
}

func TestChooseStartCheckpointInvalidTerritory(t *testing.T) {
	room := fixtureFullRoom(t)
	room.RoomID = "oslo-1"

	client := newTestClient(t, NewRoomStore(room))
	invalidTerritoryID := string(MapNodeIDs[0])

	body := `{
		"playerId": "player-1",
		"checkpointTerritoryId": "` + invalidTerritoryID + `"
	}`

	client.postErr(
		"/rooms/oslo-1/setup",
		body,
		http.StatusBadRequest,
	)
}

func TestChooseStartCheckpointInvalidPhase(t *testing.T) {
	room := fixtureWaitingRoomWithPlayer("oslo-1", fixturePlayer("player-1"))

	client := newTestClient(t, NewRoomStore(room))

	body := `{
		"playerId": "player-1",
		"checkpointTerritoryId": "lørenskog_cp"
	}`

	client.postErr(
		"/rooms/oslo-1/setup",
		body,
		http.StatusConflict,
	)
}
