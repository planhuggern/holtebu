package osloconquest_test

import (
	. "holtebu-server/osloconquest"
	"net/http"
	"testing"
)

func TestCreateRoom(t *testing.T) {
	client := newTestClient(
		t,
		NewRoomStore(),
	)

	body := `{
		"room": "oslo-3",
		"player": {"id": "black", "name": "Black Player"}
	}`

	client.post(
		"/rooms",
		body,
		http.StatusCreated,
	)

	room := client.getRoom("oslo-3")

	if room.RoomID != "oslo-3" {
		t.Fatalf("expected oslo-3; got %s", room.RoomID)
	}

	if len(room.Players) != 1 {
		t.Fatalf("expected 1 player; got %d", len(room.Players))
	}
}

func TestJoinRoomSuccess(t *testing.T) {
	store := NewRoomStore(
		fixtureWaitingRoom("oslo-1", fixturePlayer("red")),
		fixtureWaitingRoom("oslo-2", fixturePlayer("blue")),
	)

	client := newTestClient(t, store)
	body := `{
		"player": {"id": "green", "name": "Green Player"}
	}`

	client.post(
		"/rooms/oslo-1/join",
		body,
		http.StatusOK,
	)

	joinedRoom := client.getRoom(
		"oslo-1",
	)

	if len(joinedRoom.Players) != 2 {
		t.Fatalf("expected 2 players in room; got %d", len(joinedRoom.Players))
	}

	if joinedRoom.Phase != PhaseSetup {
		t.Fatalf("expected room phase to be in setup; got %s", joinedRoom.Phase)
	}

	if !joinedRoom.Started {
		t.Fatalf("expected room to be started; got not started")
	}

	if joinedRoom.RoomID != "oslo-1" {
		t.Fatalf("expected response body to contain room oslo-1; got %s", joinedRoom.RoomID)
	}
}

func TestGetRoom(t *testing.T) {
	client := newTestClient(t,
		NewRoomStore(
			fixtureWaitingRoom("oslo-1", fixturePlayer("red")),
		),
	)

	room := client.getRoom(
		"oslo-1",
	)

	if room.RoomID != "oslo-1" {
		t.Fatalf("expected response body to contain room oslo-1; got %s", room.RoomID)
	}
}

func TestListRooms(t *testing.T) {
	client := newTestClient(t,
		NewRoomStore(
			fixtureWaitingRoom("oslo-1", fixturePlayer("red")),
			fixtureWaitingRoom("oslo-2", fixturePlayer("blue")),
		),
	)

	body := client.listRooms()

	contains := func(roomID string) bool {
		for _, r := range body.Rooms {
			if r.RoomID == RoomID(roomID) {
				return true
			}
		}
		return false
	}

	if !contains("oslo-1") || !contains("oslo-2") {
		t.Fatalf("Expected response body to contain rooms oslo-1 and oslo-2; got %+v", body.Rooms)
	}
}

func TestCreateBotRoom(t *testing.T) {
	client := newTestClient(t, NewRoomStore(
		fixtureWaitingRoom("Notbot", fixturePlayer("Notbotplayer")),
	))

	body := `{
		"player": {"id": "bot", "name": "Bot Player"}
	}`

	client.post(
		"/rooms/bot",
		body,
		http.StatusCreated,
	)

	room := client.getRoom("bot")

	if room.RoomID != "bot" {
		t.Fatalf("expected response body to contain room bot; got %s", room.RoomID)
	}
	if len(room.Players) != 2 {
		t.Fatalf("expected 2 players in room; got %d", len(room.Players))
	}
	if !room.Started {
		t.Fatalf("expected room to be started; got not started")
	}

}

func TestJoinRoomErrors(t *testing.T) {
	tests := []struct {
		name        string
		roomID      string
		body        string
		wantStatus  int
		setupClient func(t *testing.T) *TestClient
	}{
		{
			name:        "room not found",
			roomID:      "nonexistent",
			body:        `{"player": {"id": "green", "name": "Green Player"}}`,
			wantStatus:  http.StatusNotFound,
			setupClient: fixtureStore,
		},
		{
			name:        "invalid JSON",
			roomID:      "oslo-1",
			body:        `{"player": {"id": "green", "name": "Green Player"`,
			wantStatus:  http.StatusBadRequest,
			setupClient: fixtureStore,
		},
		{
			name:        "missing player ID",
			roomID:      "oslo-1",
			body:        `{"player": {"id": "", "name": "Blue Player"}}`,
			wantStatus:  http.StatusBadRequest,
			setupClient: fixtureStore,
		},
		{
			name:        "room full",
			roomID:      "oslo-1",
			body:        `{"player": {"id": "green", "name": "Too late to join"}}`,
			wantStatus:  http.StatusConflict,
			setupClient: fixtureClientWithFullRoom,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testClient := tt.setupClient(t)

			testClient.post(
				"/rooms/"+tt.roomID+"/join",
				tt.body,
				tt.wantStatus,
			)
		})
	}
}
