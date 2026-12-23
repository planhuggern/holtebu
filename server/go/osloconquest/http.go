package osloconquest

import (
	"encoding/json"
	"net/http"
	"strings"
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
	//This route handles requests for creating and listing rooms
	mux.HandleFunc("/api/oslo-conquest/rooms",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
				case http.MethodPost:
					handleCreateRoom(store).ServeHTTP(w, r)
				case http.MethodGet:
					handleListRooms(store).ServeHTTP(w, r)
				default:
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})
	//This route handles requests for specific rooms by ID
	mux.HandleFunc("/api/oslo-conquest/rooms/",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
				case http.MethodGet:
					handleGetRoom(store).ServeHTTP(w, r)
				default:
					http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				}
		})

}

func handleCreateRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		roomId := strings.TrimPrefix(r.URL.Path, "/api/oslo-conquest/rooms/")
		room, found := store.GetRoom(roomId)
		if !found {
			http.Error(w, "room not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(room)
	}
}

func handleListRooms(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rooms := store.ListRooms()
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(rooms)
	}
}
