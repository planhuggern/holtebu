package osloconquest

import (
	"net/http"
)

func NewHandler(store *RoomStore) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/oslo-conquest/rooms",
		handleCreateRoom(store))

	mux.HandleFunc("GET /api/oslo-conquest/rooms",
		handleListRooms(store))

	mux.HandleFunc("GET /api/oslo-conquest/rooms/{roomID}",
		handleGetRoom(store))

	mux.HandleFunc("POST /api/oslo-conquest/rooms/{roomID}/join",
		handleJoinRoom(store))

	mux.HandleFunc("POST /api/oslo-conquest/rooms/bot",
		handleCreateBotRoom(store))

	mux.HandleFunc("POST /api/oslo-conquest/rooms/{roomID}/setup",
		handleSetupRoom(store))

	return mux
}
