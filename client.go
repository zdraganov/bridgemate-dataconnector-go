package dataconnector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the Data Connector on this computer at its default port.
const DefaultBaseURL = "http://localhost:5079"

// Client talks to one Data Connector over http. It holds no state between
// requests and is safe for concurrent use, though the Data Connector answers
// Busy while it is still handling a request.
type Client struct {
	// BaseURL is the address of the Data Connector, e.g.
	// "http://192.168.1.50:5079". A remote Data Connector needs "Local
	// network hosting" switched on in BCS.
	BaseURL string
	// ClubID and LicenceKey are the credentials of the club that uses the
	// scoring program. Sent with every request.
	ClubID     string
	LicenceKey string
	// HTTPClient sends the requests. The default one has no proxy, as the
	// Data Connector requires, and a timeout of 2 minutes: InitializeEvent
	// can wait for BCS to start.
	HTTPClient *http.Client
}

// New returns a client for the Data Connector at baseURL ("" for
// DefaultBaseURL).
func New(baseURL, clubID, licenceKey string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		ClubID:     clubID,
		LicenceKey: licenceKey,
		HTTPClient: &http.Client{
			Timeout:   2 * time.Minute,
			Transport: &http.Transport{Proxy: nil}, // never through a proxy
		},
	}
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Transport: &http.Transport{Proxy: nil}}
}

// Version checks that the Data Connector can be reached and returns its
// version text ("Bridgemate dataconnector service version ...").
func (c *Client) Version(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/", nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", &Error{Command: CmdConnect, Type: ErrNoConnection, Err: err}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return "", &Error{Command: CmdConnect, Type: ErrNoConnection, Err: err}
	}
	if resp.StatusCode != http.StatusOK {
		return "", &Error{Command: CmdConnect, Type: ErrNoConnection, Message: resp.Status}
	}
	return strings.TrimSpace(string(body)), nil
}

// Raw is data that is already serialized: Do sends it as SerializedData as is.
type Raw string

// Do sends one request and returns the response. data is serialized as JSON
// into SerializedData; nil sends an empty SerializedData and a Raw value is
// sent as is. An Error response is returned as an *Error together with the
// response; a Warning response is not an error: check resp.DataType.
func (c *Client) Do(ctx context.Context, cmd Command, sessionGUID string, data any) (*Response, error) {
	var serialized string
	switch d := data.(type) {
	case nil:
	case Raw:
		serialized = string(d)
	default:
		b, err := json.Marshal(d)
		if err != nil {
			return nil, fmt.Errorf("dataconnector: %v: %w", cmd, err)
		}
		serialized = string(b)
	}
	body, err := json.Marshal(Request{
		Command:        cmd,
		ClubID:         c.ClubID,
		LicenceKey:     c.LicenceKey,
		SessionGUID:    sessionGUID,
		SerializedData: serialized,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/dc-scoringprogram", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	hresp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, &Error{Command: cmd, Type: ErrNoConnection, Err: err}
	}
	defer hresp.Body.Close()
	rbody, err := io.ReadAll(hresp.Body)
	if err != nil {
		return nil, &Error{Command: cmd, Type: ErrNoConnection, Err: err}
	}
	if hresp.StatusCode != http.StatusOK {
		// The request did not reach the Data Connector's handler.
		return nil, &Error{Command: cmd, Type: ErrNoConnection, Message: hresp.Status + ": " + snippet(rbody)}
	}
	if len(bytes.TrimSpace(rbody)) == 0 {
		return nil, &Error{Command: cmd, Type: ErrEmptyResponse}
	}
	var resp Response
	if err := json.Unmarshal(rbody, &resp); err != nil {
		return nil, &Error{Command: cmd, Type: ErrUnknown, Message: "unreadable response: " + snippet(rbody), Err: err}
	}
	if resp.DataType == DataError {
		return &resp, &Error{Command: cmd, Type: resp.ErrorType, Message: resp.Message()}
	}
	if resp.RequestCommand != cmd {
		return &resp, &Error{Command: cmd, Type: ErrUnexpectedCommand,
			Message: "the response answers " + resp.RequestCommand.String()}
	}
	return &resp, nil
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// decode reads SerializedData into v after checking the DataType.
func decode(resp *Response, want DataType, v any) error {
	if resp.DataType != want {
		return &Error{Command: resp.RequestCommand, Type: ErrWrongDataType,
			Message: fmt.Sprintf("data type %d, want %d: %s", resp.DataType, want, resp.Message())}
	}
	if resp.SerializedData == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(resp.SerializedData), v); err != nil {
		return &Error{Command: resp.RequestCommand, Type: ErrWrongDataType, Message: err.Error(), Err: err}
	}
	return nil
}

// Ping sends text and returns what the Data Connector echoes.
func (c *Client) Ping(ctx context.Context, text string) (string, error) {
	resp, err := c.Do(ctx, CmdPing, "", text)
	if err != nil {
		return "", err
	}
	return resp.Message(), nil
}

// InitializeEvent creates a new event with its sessions and movements.
func (c *Client) InitializeEvent(ctx context.Context, init InitDTO) (*Response, error) {
	return c.Do(ctx, CmdInitializeEvent, "", init)
}

// ContinueEvent makes BCS carry on with an event it already knows.
func (c *Client) ContinueEvent(ctx context.Context, cont ContinueDTO) (*Response, error) {
	return c.Do(ctx, CmdContinueEvent, "", cont)
}

// AddSession adds a session to the event add.EventGUID.
func (c *Client) AddSession(ctx context.Context, add AddSessionDTO) (*Response, error) {
	if add.ClubID == "" {
		add.ClubID = c.ClubID
	}
	return c.Do(ctx, CmdAddSession, add.EventGUID, add)
}

// MovementUpdate is the answer to UpdateMovement.
type MovementUpdate struct {
	// Changes lists the changed tables; a deleted table has no rounds.
	Changes *SectionUpdateDTO
	// NoUpdates is set when the movement sent was the one already known.
	NoUpdates bool
}

// UpdateMovement changes, adds or deletes (IsDeleted) a section.
func (c *Client) UpdateMovement(ctx context.Context, upd SectionUpdateDTO) (MovementUpdate, error) {
	if upd.ClubID == "" {
		upd.ClubID = c.ClubID
	}
	resp, err := c.Do(ctx, CmdUpdateMovement, upd.SessionGUID, upd)
	if err != nil {
		return MovementUpdate{}, err
	}
	if resp.DataType == DataWarning && resp.ErrorType == ErrNoUpdates {
		return MovementUpdate{NoUpdates: true}, nil
	}
	var out MovementUpdate
	if resp.SerializedData != "" && strings.HasPrefix(strings.TrimSpace(resp.SerializedData), "{") {
		out.Changes = new(SectionUpdateDTO)
		if err := json.Unmarshal([]byte(resp.SerializedData), out.Changes); err != nil {
			return out, &Error{Command: CmdUpdateMovement, Type: ErrWrongDataType, Message: err.Error(), Err: err}
		}
	}
	return out, nil
}

// UpdateScoringGroups changes or deletes (IsDeleted) scoring groups of a session.
func (c *Client) UpdateScoringGroups(ctx context.Context, sessionGUID string, groups []ScoringGroupDTO) error {
	return c.put(ctx, CmdUpdateScoringGroups, sessionGUID, groups)
}

// PutResults sends new or corrected results.
func (c *Client) PutResults(ctx context.Context, sessionGUID string, results []ResultDTO) error {
	return c.put(ctx, CmdPutResults, sessionGUID, results)
}

// PutPlayerData sends players who may play in the session.
func (c *Client) PutPlayerData(ctx context.Context, sessionGUID string, players []PlayerDataDTO) error {
	return c.put(ctx, CmdPutPlayerData, sessionGUID, players)
}

// PutParticipations seats players.
func (c *Client) PutParticipations(ctx context.Context, sessionGUID string, parts []ParticipationDTO) error {
	return c.put(ctx, CmdPutParticipations, sessionGUID, parts)
}

// PutHandrecords sends deals. BCS takes over the cards only.
func (c *Client) PutHandrecords(ctx context.Context, sessionGUID string, deals []HandrecordDTO) error {
	return c.put(ctx, CmdPutHandrecords, sessionGUID, deals)
}

// PutBridgemate2Settings sends Bridgemate 2 settings, one per section.
func (c *Client) PutBridgemate2Settings(ctx context.Context, sessionGUID string, s []Bridgemate2SettingsDTO) error {
	return c.put(ctx, CmdPutBridgemate2Settings, sessionGUID, s)
}

// PutBridgemate3Settings sends Bridgemate 3 settings.
func (c *Client) PutBridgemate3Settings(ctx context.Context, sessionGUID string, s []Bridgemate3SettingsDTO) error {
	return c.put(ctx, CmdPutBridgemate3Settings, sessionGUID, s)
}

// PutTdCalls sends new statuses of TD calls.
func (c *Client) PutTdCalls(ctx context.Context, sessionGUID string, calls []TdCallDTO) error {
	return c.put(ctx, CmdPutTdCalls, sessionGUID, calls)
}

func (c *Client) put(ctx context.Context, cmd Command, sessionGUID string, data any) error {
	_, err := c.Do(ctx, cmd, sessionGUID, data)
	return err
}

// Batch is what a poll returns: the items and the id to accept them with.
type Batch[T any] struct {
	Items           []T
	LastQueueItemID int64 // zero when there are no items
}

func poll[T any](ctx context.Context, c *Client, cmd Command, sessionGUID string, want DataType) (Batch[T], error) {
	resp, err := c.Do(ctx, cmd, sessionGUID, nil)
	if err != nil {
		return Batch[T]{}, err
	}
	var b Batch[T]
	if err := decode(resp, want, &b.Items); err != nil {
		return Batch[T]{}, err
	}
	b.LastQueueItemID = resp.LastQueueItemID
	return b, nil
}

func (c *Client) accept(ctx context.Context, cmd Command, sessionGUID string, lastID int64) error {
	_, err := c.Do(ctx, cmd, sessionGUID, Raw(strconv.FormatInt(lastID, 10)))
	return err
}

// PollNewResults returns the results not accepted yet. Process them, then
// AcceptResults with the batch's LastQueueItemID; until then they come again.
func (c *Client) PollNewResults(ctx context.Context, sessionGUID string) (Batch[ResultDTO], error) {
	return poll[ResultDTO](ctx, c, CmdPollQueueForNewResults, sessionGUID, DataResults)
}

// PollAllResults returns all results of the session, accepted or not.
func (c *Client) PollAllResults(ctx context.Context, sessionGUID string) (Batch[ResultDTO], error) {
	return poll[ResultDTO](ctx, c, CmdPollQueueForAllResults, sessionGUID, DataResults)
}

// AcceptResults marks the results up to and including lastID as processed.
func (c *Client) AcceptResults(ctx context.Context, sessionGUID string, lastID int64) error {
	return c.accept(ctx, CmdAcceptResultQueueItems, sessionGUID, lastID)
}

// PollNewPlayerData returns the player data not accepted yet.
func (c *Client) PollNewPlayerData(ctx context.Context, sessionGUID string) (Batch[PlayerDataDTO], error) {
	return poll[PlayerDataDTO](ctx, c, CmdPollQueueForNewPlayerData, sessionGUID, DataPlayerData)
}

// PollAllPlayerData returns all player data of the session.
func (c *Client) PollAllPlayerData(ctx context.Context, sessionGUID string) (Batch[PlayerDataDTO], error) {
	return poll[PlayerDataDTO](ctx, c, CmdPollQueueForAllPlayerData, sessionGUID, DataPlayerData)
}

// AcceptPlayerData marks the player data up to and including lastID as processed.
func (c *Client) AcceptPlayerData(ctx context.Context, sessionGUID string, lastID int64) error {
	return c.accept(ctx, CmdAcceptPlayerDataQueueItems, sessionGUID, lastID)
}

// PollNewParticipations returns the participations not accepted yet.
func (c *Client) PollNewParticipations(ctx context.Context, sessionGUID string) (Batch[ParticipationDTO], error) {
	return poll[ParticipationDTO](ctx, c, CmdPollQueueForNewParticipations, sessionGUID, DataParticipations)
}

// PollAllParticipations returns all participations of the session.
func (c *Client) PollAllParticipations(ctx context.Context, sessionGUID string) (Batch[ParticipationDTO], error) {
	return poll[ParticipationDTO](ctx, c, CmdPollQueueForAllParticipations, sessionGUID, DataParticipations)
}

// AcceptParticipations marks the participations up to and including lastID as processed.
func (c *Client) AcceptParticipations(ctx context.Context, sessionGUID string, lastID int64) error {
	return c.accept(ctx, CmdAcceptParticipantQueueItems, sessionGUID, lastID)
}

// PollNewHandrecords returns the hand records not accepted yet.
func (c *Client) PollNewHandrecords(ctx context.Context, sessionGUID string) (Batch[HandrecordDTO], error) {
	return poll[HandrecordDTO](ctx, c, CmdPollQueueForNewHandrecords, sessionGUID, DataHandrecords)
}

// PollAllHandrecords returns all hand records of the session.
func (c *Client) PollAllHandrecords(ctx context.Context, sessionGUID string) (Batch[HandrecordDTO], error) {
	return poll[HandrecordDTO](ctx, c, CmdPollQueueForAllHandrecords, sessionGUID, DataHandrecords)
}

// AcceptHandrecords marks the hand records up to and including lastID as processed.
func (c *Client) AcceptHandrecords(ctx context.Context, sessionGUID string, lastID int64) error {
	return c.accept(ctx, CmdAcceptHandrecordQueueItems, sessionGUID, lastID)
}

// PollNewTdCalls returns the TD calls not accepted yet.
func (c *Client) PollNewTdCalls(ctx context.Context, sessionGUID string) (Batch[TdCallDTO], error) {
	return poll[TdCallDTO](ctx, c, CmdPollQueueForNewTdCalls, sessionGUID, DataTdCalls)
}

// PollAllTdCalls returns all TD calls of the session.
func (c *Client) PollAllTdCalls(ctx context.Context, sessionGUID string) (Batch[TdCallDTO], error) {
	return poll[TdCallDTO](ctx, c, CmdPollQueueForAllTdCalls, sessionGUID, DataTdCalls)
}

// AcceptTdCalls marks the TD calls up to and including lastID as processed.
func (c *Client) AcceptTdCalls(ctx context.Context, sessionGUID string, lastID int64) error {
	return c.accept(ctx, CmdAcceptTdCallQueueItems, sessionGUID, lastID)
}

// GetMovement returns the movement of one section as the Data Connector knows it.
func (c *Client) GetMovement(ctx context.Context, sessionGUID, letters string) (SectionDTO, error) {
	type key struct {
		SessionGUID string `json:"SessionGuid"`
		Letters     string `json:"Letters"`
	}
	var s SectionDTO
	resp, err := c.Do(ctx, CmdGetMovement, sessionGUID, key{sessionGUID, letters})
	if err != nil {
		return s, err
	}
	return s, decode(resp, DataMovement, &s)
}

// GetAllMovements returns the movements of all sections of a session.
func (c *Client) GetAllMovements(ctx context.Context, sessionGUID string) ([]SectionDTO, error) {
	var s []SectionDTO
	resp, err := c.Do(ctx, CmdGetAllMovements, sessionGUID, nil)
	if err != nil {
		return nil, err
	}
	return s, decode(resp, DataSessions, &s)
}

// ManageBCS asks what BCS runs or knows, or asks it to shut down. For
// ManageShutDownNow it returns nil.
func (c *Client) ManageBCS(ctx context.Context, cmd ManageCommand) (*BCSManagementResponseDTO, error) {
	resp, err := c.Do(ctx, CmdManageBCS, "", BCSManagementRequestDTO{Command: cmd})
	if err != nil {
		return nil, err
	}
	if cmd == ManageShutDownNow {
		return nil, nil
	}
	want := DataEventInfo
	if cmd == ManageGetAllSessionsInformation {
		want = DataAllSessionsInfo
	}
	out := new(BCSManagementResponseDTO)
	return out, decode(resp, want, out)
}

// ClearData removes everything the Data Connector holds for all sessions.
// Only when no event is in progress.
func (c *Client) ClearData(ctx context.Context) error {
	_, err := c.Do(ctx, CmdClearData, "", nil)
	return err
}

// IsErrorType reports whether err is an *Error of type t.
func IsErrorType(err error, t ErrorType) bool {
	var e *Error
	return errors.As(err, &e) && e.Type == t
}
