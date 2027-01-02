package osloconquest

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
