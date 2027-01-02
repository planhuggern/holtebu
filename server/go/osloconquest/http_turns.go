package osloconquest

import "net/http"

type ChooseStartCheckpointRequest struct {
	PlayerID              PlayerID  `json:"playerId"`
	CheckpointTerritoryID MapNodeID `json:"checkpointTerritoryId"`
}

func handleSetupRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID := r.PathValue("roomID")
		var req ChooseStartCheckpointRequest
		if !decodeJSON(w, r, &req) {
			return
		}

		if req.PlayerID == "" || req.CheckpointTerritoryID == "" {
			http.Error(w, "missing required fields", http.StatusBadRequest)
			return
		}

		updateRoom(w, store, roomID, func(room Room) (Room, error) {
			return ChooseStartCheckpoint(
				room, req.PlayerID, req.CheckpointTerritoryID,
			)
		})
	}
}
