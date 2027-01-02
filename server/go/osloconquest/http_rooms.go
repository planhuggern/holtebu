package osloconquest

import "net/http"

type playerRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func toPlayer(req playerRequest) Player {
	return Player{
		ID:   PlayerID(req.ID),
		Name: req.Name,
	}
}

type createRoomRequest struct {
	Room   string        `json:"room"`
	Player playerRequest `json:"player"`
}

type joinRoomRequest struct {
	Player playerRequest `json:"player"`
}

func handleCreateRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createRoomRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		roomID := req.Room
		player := toPlayer(req.Player)
		room, err := store.CreateWaitingRoom(roomID, player)
		if err != nil {
			http.Error(w, err.Error(), errorStatus(err))
			return
		}
		writeJSON(w, http.StatusCreated, toRoomResponse(room))
	}
}

func handleGetRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID := r.PathValue("roomID")
		room, found := store.GetRoom(roomID)
		if !found {
			http.Error(w, "room not found", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, toRoomResponse(room))
	}
}

func handleListRooms(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rooms := store.ListRooms()
		writeJSON(w, http.StatusOK, toRoomListResponse(rooms))
	}
}

func handleJoinRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID := r.PathValue("roomID")
		var req joinRoomRequest
		if !decodeJSON(w, r, &req) {
			return
		}

		player := toPlayer(req.Player)

		updateRoom(w, store, roomID, func(room Room) (Room, error) {
			return AddPlayer(room, player)
		})
	}
}

func handleCreateBotRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createRoomRequest
		if !decodeJSON(w, r, &req) {
			return
		}
		roomID := req.Room
		player := toPlayer(req.Player)
		room, err := store.CreateBotRoom(roomID, player)
		if err != nil {
			http.Error(w, err.Error(), errorStatus(err))
			return
		}
		writeJSON(w, http.StatusCreated, toRoomResponse(room))
	}
}
