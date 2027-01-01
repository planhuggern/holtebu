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

// general post request that expects a specific status code
func (c *TestClient) post(path string, body string, expectedStatus int) *httptest.ResponseRecorder {
	c.t.Helper()
	reader := strings.NewReader(body)
	return c.request(http.MethodPost, path, reader, expectedStatus)
}

// post request that expects an error response
func (c *TestClient) postErr(
	path string,
	body string,
	expectedStatus int,
) {
	c.t.Helper()

	c.post(path, body, expectedStatus)
}

func (c *TestClient) postRoom(path string, body string) RoomResponse {
	c.t.Helper()

	response := c.post(path, body, http.StatusOK)

	var room RoomResponse
	if err := json.NewDecoder(response.Body).Decode(&room); err != nil {
		c.t.Fatalf("decode room response: %v", err)
	}

	return room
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
