package osloconquest_test

import (
	"fmt"
	"testing"

	. "holtebu-server/osloconquest"
)

func fixtureWaitingRoom(roomid string, player Player) Room {
	return NewWaitingRoom(roomid, player)
}

func fixturePlayer(id string) Player {
	return Player{
		ID:   PlayerID(id),
		Name: id + " Player",
	}
}

func fixtureStore(t *testing.T) *TestClient {
	store := NewRoomStore(
		fixtureWaitingRoom("oslo-1", fixturePlayer("red")),
	)
	return newTestClient(t, store)
}

func fixtureClientWithFullRoom(t *testing.T) *TestClient {
	t.Helper()

	store := NewRoomStore(
		fixtureFullRoom(t, "oslo-1"),
	)

	return newTestClient(t, store)
}

func fixtureFullRoom(t *testing.T, roomid string) Room {
	t.Helper()

	room := fixtureWaitingRoom(roomid, fixturePlayer("player-1"))

	var err error
	for len(room.Players) < MaxPlayers {
		id := fmt.Sprintf("player-%d", len(room.Players)+1)

		room, err = AddPlayer(room, fixturePlayer(id))
		if err != nil {
			t.Fatalf("failed to add player: %v", err)
		}
	}

	return room
}
