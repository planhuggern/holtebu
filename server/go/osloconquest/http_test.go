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


