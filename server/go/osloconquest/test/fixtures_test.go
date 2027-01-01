package osloconquest_test

import (
	"fmt"
	"testing"

	. "holtebu-server/osloconquest"
)

func fixtureWaitingRoomWithPlayer(roomid string, player Player) Room {
	return NewWaitingRoom(roomid, player)
}

func fixturePlayer(id string) Player {
	return Player{
		ID:   PlayerID(id),
		Name: id + " Player",
	}
}

func fixtureWaitingRoom(t *testing.T) Room {
	return fixtureWaitingRoomWithPlayer("oslo-1", fixturePlayer("player-1"))
}

func fixtureFullRoom(t *testing.T) Room {
	t.Helper()

	room := fixtureWaitingRoom(t)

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
