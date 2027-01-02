package osloconquest

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}

func errorStatus(err error) int {
	switch {
	case errors.Is(err, ErrInvalidPlayer), errors.Is(err, ErrInvalidCheckpoint):
		return http.StatusBadRequest
	case errors.Is(err, ErrRoomNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrRoomFull),
		errors.Is(err, ErrRoomExists),
		errors.Is(err, ErrPlayerAlreadyInRoom),
		errors.Is(err, ErrNotActivePlayer),
		errors.Is(err, ErrInvalidPhase):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func updateRoom(
	w http.ResponseWriter,
	store *RoomStore,
	roomID string,
	action func(Room) (Room, error),
) {
	room, err := store.UpdateRoom(roomID, action)
	if err != nil {
		http.Error(w, err.Error(), errorStatus(err))
		return
	}
	writeJSON(w, http.StatusOK, toRoomResponse(room))
}
