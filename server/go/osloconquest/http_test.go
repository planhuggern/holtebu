package osloconquest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// setupStore creates a RoomStore with a pre-existing room for testing.
func setupStore(t *testing.T) *RoomStore {
	store := NewRoomStore()
	_, err := store.CreateWaitingRoom("oslo-1", Player{
		ID:   "red",
		Name: "Espen",
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	_, err = store.CreateWaitingRoom("oslo-2", Player{
		ID:   "blue",
		Name: "Blue Player",
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	return store
}

func setupFullRoomStore(t *testing.T) *RoomStore {
	store := setupStore(t)
	_, err := store.UpdateRoom("oslo-1", func(room Room) (Room, error) {
		room, err := AddPlayer(room, Player{ID: "green", Name: "Green Player"})
		return room, err
	})
	if err != nil {
		t.Fatalf("setup full room: %v", err)
	}
	return store
}

func TestCreateRoom(t *testing.T) {
	store := setupStore(t)

	mux := NewHandler(store)

	body := strings.NewReader(`{
		"room": "oslo-3",
		"player": {"id": "black", "name": "Black Player"}
	}`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/oslo-conquest/rooms",
		body)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d; got %d", http.StatusCreated, response.Code)
	}
}

func TestGetRoom(t *testing.T) {
	store := setupStore(t)
	mux := NewHandler(store)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/oslo-conquest/rooms/oslo-1",
		nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d; got %d", http.StatusOK, response.Code)
	}

	var room RoomResponse
	if err := json.NewDecoder(response.Body).Decode(&room); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if room.RoomID != "oslo-1" {
		t.Fatalf("expected response body to contain room oslo-1; got %s", room.RoomID)
	}

}

func TestListRooms(t *testing.T) {
	store := setupStore(t)
	mux := NewHandler(store)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/oslo-conquest/rooms",
		nil,
	)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	var body roomListResponse

	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}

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

func TestJoinRoomSuccess(t *testing.T) {
	store := setupStore(t)
	mux := NewHandler(store)

	body := strings.NewReader(`{
		"player": {"id": "green", "name": "Green Player"}
	}`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/oslo-conquest/rooms/oslo-1/join",
		body)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d; got %d", http.StatusOK, response.Code)
	}

	request = httptest.NewRequest(
		http.MethodGet,
		"/api/oslo-conquest/rooms/oslo-1",
		nil)
	response = httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("get room status = %d, want %d", response.Code, http.StatusOK)
	}

	var room RoomResponse
	if err := json.NewDecoder(response.Body).Decode(&room); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(room.Players) != 2 {
		t.Fatalf("expected 2 players in room; got %d", len(room.Players))
	}

	if room.Phase != PhaseSetup {
		t.Fatalf("expected room phase to be in setup; got %s", room.Phase)
	}

	if !room.Started {
		t.Fatalf("expected room to be started; got not started")
	}

	if room.RoomID != "oslo-1" {
		t.Fatalf("expected response body to contain room oslo-1; got %s", room.RoomID)
	}
}

func TestJoinRoomErrors(t *testing.T) {
	tests := []struct {
		name       string
		roomID     string
		body       string
		wantStatus int
		setupStore func(t *testing.T) *RoomStore
	}{
		{
			name:       "room not found",
			roomID:     "nonexistent",
			body:       `{"player": {"id": "green", "name": "Green Player"}}`,
			wantStatus: http.StatusNotFound,
			setupStore: setupStore,
		},
		{
			name:       "invalid JSON",
			roomID:     "oslo-1",
			body:       `{"player": {"id": "green", "name": "Green Player"`,
			wantStatus: http.StatusBadRequest,
			setupStore: setupStore,
		},
		{
			name:       "missing player ID",
			roomID:     "oslo-1",
			body:       `{"player": {"id": "", "name": "Blue Player"}}`,
			wantStatus: http.StatusBadRequest,
			setupStore: setupStore,
		},
		{
			name:       "room full",
			roomID:     "oslo-1",
			body:       `{"player": {"id": "blue", "name": ""}}`,
			wantStatus: http.StatusConflict,
			setupStore: setupFullRoomStore,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := tt.setupStore(t)
			mux := NewHandler(store)

			body := strings.NewReader(tt.body)
			request := httptest.NewRequest(
				http.MethodPost,
				"/api/oslo-conquest/rooms/"+tt.roomID+"/join",
				body)
			request.Header.Set("Content-Type", "application/json")

			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("expected status %d; got %d", tt.wantStatus, response.Code)
			}
		})
	}
}

func TestCreateBotRoom(t *testing.T) {
	store := setupStore(t)
	mux := NewHandler(store)

	body := strings.NewReader(`{
		"player": {"id": "bot", "name": "Bot Player"}
	}`)

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/oslo-conquest/rooms/bot",
		body)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("expected status %d; got %d", http.StatusCreated, response.Code)
	}

	var room RoomResponse
	if err := json.NewDecoder(response.Body).Decode(&room); err != nil {
		t.Fatalf("decode response: %v", err)
	}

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
