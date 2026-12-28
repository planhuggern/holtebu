package osloconquest_test

import (
	"encoding/json"
	. "holtebu-server/osloconquest"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type TestClient struct {
	t       *testing.T
	handler http.Handler
}

func newTestClient(t *testing.T, store *RoomStore) *TestClient {
	return &TestClient{
		t:       t,
		handler: NewHandler(store),
	}
}

func (c *TestClient) request(
	method string,
	path string,
	body io.Reader,
	expectedStatus int,
) *httptest.ResponseRecorder {
	c.t.Helper()

	request := httptest.NewRequest(
		method,
		"/api/oslo-conquest"+path,
		body,
	)

	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	c.handler.ServeHTTP(response, request)

	if response.Code != expectedStatus {
		c.t.Fatalf(
			"%s %s: expected status %d; got %d: %s",
			method, path, expectedStatus,
			response.Code, response.Body.String(),
		)
	}

	return response
}

func (c *TestClient) get(path string, target any) {
	c.t.Helper()
	response := c.request(http.MethodGet, path, nil, http.StatusOK)
	err := json.NewDecoder(response.Body).Decode(target)
	if err != nil {
		c.t.Fatalf("failed to decode response body: %v", err)
	}
}

func (c *TestClient) post(path string, body string, expectedStatus int) *httptest.ResponseRecorder {
	c.t.Helper()
	reader := strings.NewReader(body)
	return c.request(http.MethodPost, path, reader, expectedStatus)
}

func (c *TestClient) getRoom(RoomID string) RoomResponse {
	c.t.Helper()
	var room RoomResponse
	c.get("/rooms/"+RoomID, &room)
	return room
}

func (c *TestClient) listRooms() RoomListResponse {
	c.t.Helper()
	var body RoomListResponse
	c.get("/rooms", &body)
	return body
}
