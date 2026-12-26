package osloconquest

import (
	"sync"
	"errors"
)

var ErrRoomNotFound = errors.New("room not found")

type RoomStore struct {
	mu    sync.RWMutex
	rooms map[string]Room
}

func NewRoomStore(rooms ...Room) *RoomStore {
    store := &RoomStore{
        rooms: make(map[string]Room),
    }

    for _, room := range rooms {
        store.rooms[string(room.RoomID)] = room
    }

    return store
}

func (store *RoomStore) CreateBotRoom(roomID string, player Player) (Room, error) {
	return store.createRoom(roomID, player, NewBotRoom)
}


func (store *RoomStore) CreateWaitingRoom(roomID string, player Player) (Room, error) {
	return store.createRoom(roomID, player, waitingRoomConstructor)
}	

func (store *RoomStore) createRoom(roomID string, player Player, constructor RoomConstructor) (Room, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	rooms, err := createRoom(store.rooms, roomID, player, constructor)
	if err != nil {
		return Room{}, err
	}
	store.rooms = rooms
	return store.rooms[roomID], nil
}

func (store *RoomStore) GetRoom(roomID string) (Room, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	room, exists := store.rooms[roomID]
	if !exists {
		return Room{}, false
	}
	return room.Clone(), true
}

func (store *RoomStore) ListRooms() []RoomInfo {
	store.mu.RLock()
	defer store.mu.RUnlock()
	roomInfos := summarizeRooms(store.rooms)
	return roomInfos
}

func (store *RoomStore) UpdateRoom(roomID string, updateFunc func(Room) (Room, error)) (Room, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	room, exists := store.rooms[roomID]
	if !exists {
		return Room{}, ErrRoomNotFound
	}
	room, err := updateFunc(room)
	if err != nil {
		return Room{}, err
	}
	store.rooms[roomID] = room
	return room, nil
}
