package osloconquest

import (
	"encoding/json"
	"net/http"
)

type createRoomRequest struct {
	Room   string        `json:"room"`
	Player playerRequest `json:"player"`
}

type playerRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func registerOsloConquestRoutes(mux *http.ServeMux, store *RoomStore) {
	mux.HandleFunc("/api/oslo-conquest/rooms", handleCreateRoom(store))
	mux.HandleFunc("/api/oslo-conquest/rooms/", handleGetRoom(store))
}


func handleCreateRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req createRoomRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		roomId := req.Room
		player := Player{
			ID:   PlayerID(req.Player.ID),
			Name: req.Player.Name,
		}
		room, err := store.CreateWaitingRoom(roomId, player)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(room)
	}
}

func handleGetRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		roomId := r.URL.Path[len("/api/oslo-conquest/rooms/"):]
		room, found := store.GetRoom(roomId)
		if !found {
			http.Error(w, "room not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(room)
	}
}