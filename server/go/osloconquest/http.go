package osloconquest

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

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

type ChooseStartCheckpointRequest struct {
	PlayerID              PlayerID  `json:"playerId"`
	CheckpointTerritoryID MapNodeID `json:"checkpointTerritoryId"`
}

type createRoomRequest struct {
	Room   string        `json:"room"`
	Player playerRequest `json:"player"`
}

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

type joinRoomRequest struct {
	Player playerRequest `json:"player"`
}

type RoomResponse struct {
	RoomID         RoomID                `json:"roomId"`
	Players        []Player              `json:"players"`
	Territories    map[MapNodeID]MapNode `json:"territories"`
	Phase          Phase                 `json:"phase"`
	Started        bool                  `json:"started"`
	ActivePlayerID *PlayerID             `json:"activePlayerId"`
	WinnerID       *PlayerID             `json:"winnerId"`
	Log            []LogEntry            `json:"log"`
}

type RoomListResponse struct {
	Rooms []RoomInfoResponse `json:"rooms"`
}

type RoomInfoResponse struct {
	RoomID      RoomID     `json:"roomId"`
	PlayerCount int        `json:"playerCount"`
	MaxPlayers  int        `json:"maxPlayers"`
	Started     bool       `json:"started"`
	Phase       Phase      `json:"phase"`
	Status      string     `json:"status"`
	OwnerID     PlayerID   `json:"ownerId"`
	PlayerIDs   []PlayerID `json:"playerIds"`
	Players     []string   `json:"players"`
}

func toRoomResponse(room Room) RoomResponse {
	return RoomResponse{
		RoomID:         room.RoomID,
		Players:        room.Players,
		Territories:    room.Territories,
		Phase:          room.Phase,
		Started:        room.Started,
		ActivePlayerID: room.ActivePlayerID,
		WinnerID:       room.WinnerID,
		Log:            room.Log,
	}
}

func toRoomInfoResponse(info RoomInfo) RoomInfoResponse {
	return RoomInfoResponse{
		RoomID:      info.RoomID,
		PlayerCount: len(info.Players),
		MaxPlayers:  info.MaxPlayers,
		Started:     info.Started,
		Phase:       info.Phase,
		Status:      info.Status,
		OwnerID:     info.OwnerID,
		PlayerIDs:   info.PlayerIDs,
		Players:     info.Players,
	}
}

func toRoomListResponse(rooms []RoomInfo) RoomListResponse {
	res := make([]RoomInfoResponse, len(rooms))
	for i, info := range rooms {
		res[i] = toRoomInfoResponse(info)
	}
	return RoomListResponse{
		Rooms: res,
	}
}

func NewHandler(store *RoomStore) http.Handler {
	mux := http.NewServeMux()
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
			if strings.HasSuffix(r.URL.Path, "/join") {
				handleJoinRoom(store).ServeHTTP(w, r)
			} else if strings.HasSuffix(r.URL.Path, "/bot") && r.Method == http.MethodPost {
				handleCreateBotRoom(store).ServeHTTP(w, r)
			} else if strings.HasSuffix(r.URL.Path, "/setup") && r.Method == http.MethodPost {
				handleSetupRoom(store).ServeHTTP(w, r)
			} else if r.Method == http.MethodGet {
				handleGetRoom(store).ServeHTTP(w, r)
			} else {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})

	return mux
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
		json.NewEncoder(w).Encode(toRoomResponse(room))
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
		json.NewEncoder(w).Encode(toRoomResponse(room))
	}
}

func handleListRooms(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rooms := store.ListRooms()
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(toRoomListResponse(rooms))
	}
}

func handleJoinRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		roomId := strings.TrimPrefix(r.URL.Path, "/api/oslo-conquest/rooms/")
		roomId = strings.TrimSuffix(roomId, "/join")
		var req joinRoomRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		player := toPlayer(req.Player)

		addPlayerCallback := func(room Room) (Room, error) {
			return AddPlayer(room, player)
		}
		room, err := store.UpdateRoom(roomId, addPlayerCallback)
		if err != nil {
			http.Error(w, err.Error(), errorStatus(err))
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(toRoomResponse(room))
	}
}

func handleCreateBotRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomId := strings.TrimPrefix(r.URL.Path, "/api/oslo-conquest/rooms/")
		roomId = strings.TrimSuffix(roomId, "/bot")
		var req createRoomRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		player := toPlayer(req.Player)
		room, err := store.CreateBotRoom(roomId, player)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(toRoomResponse(room))
	}
}

func handleSetupRoom(store *RoomStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomID := strings.TrimPrefix(r.URL.Path, "/api/oslo-conquest/rooms/")
		roomID = strings.TrimSuffix(roomID, "/setup")
		var req ChooseStartCheckpointRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if req.PlayerID == "" || req.CheckpointTerritoryID == "" {
			http.Error(w, "missing required fields", http.StatusBadRequest)
			return
		}

		setupCallback := func(room Room) (Room, error) {
			return ChooseStartCheckpoint(room, req.PlayerID, req.CheckpointTerritoryID)
		}
		room, err := store.UpdateRoom(roomID, setupCallback)
		if err != nil {
			http.Error(w, err.Error(), errorStatus(err))
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(toRoomResponse(room))
	}
}
