package osloconquest_test

import . "holtebu-server/osloconquest"

func fixtureWaitingRoom(roomid string, player Player) Room {
	return NewWaitingRoom(roomid, player)
}

func fixturePlayer(id string) Player {
	return Player{
		ID:   PlayerID(id),
		Name: id + " Player",
	}
}