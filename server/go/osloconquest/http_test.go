package osloconquest


import (
	"testing"
	"net/http"
	"net/http/httptest"
	"strings"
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
	return store
}


func TestCreateRoom(t *testing.T) {
	store := setupStore(t)
	mux := http.NewServeMux()

	registerOsloConquestRoutes(mux, store)

	body := strings.NewReader(`{
		"room": "oslo-2",
		"player": {"id": "blue", "name": "Red Player"}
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


func TestGetRoomAfterCreation(t *testing.T) {
	store := setupStore(t)
	mux := http.NewServeMux()

	registerOsloConquestRoutes(mux, store)

	request := httptest.NewRequest(
		http.MethodGet,
		"/api/oslo-conquest/rooms/oslo-1",
		nil)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d; got %d", http.StatusOK, response.Code)
	}

	responseBody := response.Body.String()
	if !strings.Contains(responseBody, `"ID":"oslo-1"`) {
		t.Fatalf("expected response body to contain room oslo-1; got %s", responseBody)
	}

}