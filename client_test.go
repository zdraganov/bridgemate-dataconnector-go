package dataconnector

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// fakeDC is a small stand-in for the Data Connector: it echoes Ping, keeps a
// results queue per session and records the requests.
type fakeDC struct {
	mu       sync.Mutex
	requests []Request
	results  []ResultDTO // queued, ids 1..n
	accepted int64
}

func (f *fakeDC) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && r.URL.Path == "/" {
		io.WriteString(w, "Bridgemate dataconnector service version 5.0.0")
		return
	}
	if r.Method != http.MethodPost || r.URL.Path != "/dc-scoringprogram" {
		http.NotFound(w, r)
		return
	}
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, req)
	resp := Response{RequestCommand: req.Command, DataType: DataOK, SessionGUID: req.SessionGUID}
	msg := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	switch req.Command {
	case CmdPing:
		resp.SerializedData = req.SerializedData
	case CmdPutResults:
		var rs []ResultDTO
		json.Unmarshal([]byte(req.SerializedData), &rs)
		if len(rs) == 0 {
			resp.DataType, resp.SerializedData = DataNone, msg("nothing to do")
			break
		}
		for _, r := range rs {
			if !ValidGUID(r.SessionGUID) {
				resp.DataType, resp.ErrorType, resp.SerializedData = DataError, ErrValidation, msg("SessionGuid is not valid.")
				break
			}
		}
		if resp.DataType != DataError {
			f.results = append(f.results, rs...)
		}
	case CmdPollQueueForNewResults:
		resp.DataType = DataResults
		items := f.results[f.accepted:]
		b, _ := json.Marshal(items)
		resp.SerializedData = string(b)
		if len(items) > 0 {
			resp.LastQueueItemID = int64(len(f.results))
		}
	case CmdAcceptResultQueueItems:
		id, _ := strconv.ParseInt(req.SerializedData, 10, 64)
		f.accepted = id
		resp.SerializedData = msg("accepted")
	case CmdUpdateMovement:
		resp.DataType, resp.ErrorType, resp.SerializedData = DataWarning, ErrNoUpdates, msg("No updates.")
	case CmdGetAllMovements:
		resp.RequestCommand = CmdGetMovement // a confused Data Connector
	default:
		resp.DataType, resp.ErrorType, resp.SerializedData = DataError, ErrNotImplemented, msg("not implemented")
	}
	json.NewEncoder(w).Encode(resp)
}

func newFake(t *testing.T) (*fakeDC, *Client) {
	f := &fakeDC{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, New(srv.URL, "1234", "key")
}

func TestVersionAndPing(t *testing.T) {
	f, c := newFake(t)
	ctx := context.Background()
	v, err := c.Version(ctx)
	if err != nil || !strings.HasPrefix(v, "Bridgemate dataconnector service version") {
		t.Fatalf("Version = %q, %v", v, err)
	}
	got, err := c.Ping(ctx, `Hello "there"`)
	if err != nil || got != `Hello "there"` {
		t.Fatalf("Ping = %q, %v", got, err)
	}
	r := f.requests[0]
	if r.Command != CmdPing || r.ClubID != "1234" || r.LicenceKey != "key" || r.SerializedData != `"Hello \"there\""` {
		t.Fatalf("request = %+v", r)
	}
}

func TestPollAndAccept(t *testing.T) {
	_, c := newFake(t)
	ctx := context.Background()
	s := NewGUID()
	res := ResultDTO{SessionGUID: s, SectionLetters: "A", TableNumber: 1, RoundNumber: 1, BoardNumber: 1,
		ScoringDirection: ScoringBoth, PairNorthSouth: 1, PairEastWest: 2, DeclaringPair: 1,
		DeclarerDirection: DirectionSouth, Level: 3, Denomination: DenominationNoTrump, TotalTricks: 10}
	if err := c.PutResults(ctx, s, []ResultDTO{res, res}); err != nil {
		t.Fatal(err)
	}
	b, err := c.PollNewResults(ctx, s)
	if err != nil || len(b.Items) != 2 || b.LastQueueItemID != 2 || !reflect.DeepEqual(b.Items[0], res) {
		t.Fatalf("poll = %+v, %v", b, err)
	}
	// Not accepted: the next poll returns them again.
	if b2, _ := c.PollNewResults(ctx, s); len(b2.Items) != 2 {
		t.Fatalf("second poll = %d items", len(b2.Items))
	}
	if err := c.AcceptResults(ctx, s, b.LastQueueItemID); err != nil {
		t.Fatal(err)
	}
	if b3, _ := c.PollNewResults(ctx, s); len(b3.Items) != 0 || b3.LastQueueItemID != 0 {
		t.Fatalf("after accept = %+v", b3)
	}
}

func TestErrors(t *testing.T) {
	_, c := newFake(t)
	ctx := context.Background()

	err := c.PutResults(ctx, "bad", []ResultDTO{{SessionGUID: "bad"}})
	var e *Error
	if !errors.As(err, &e) || e.Type != ErrValidation || e.Message != "SessionGuid is not valid." || e.Retryable() {
		t.Fatalf("validation error = %#v", err)
	}
	if err := c.ClearData(ctx); !IsErrorType(err, ErrNotImplemented) {
		t.Fatalf("ClearData = %v", err)
	}
	if _, err := c.GetAllMovements(ctx, NewGUID()); !IsErrorType(err, ErrUnexpectedCommand) {
		t.Fatalf("GetAllMovements = %v", err)
	}
	up, err := c.UpdateMovement(ctx, SectionUpdateDTO{SessionGUID: NewGUID(), Letters: "A"})
	if err != nil || !up.NoUpdates {
		t.Fatalf("UpdateMovement = %+v, %v", up, err)
	}

	dead := New("http://127.0.0.1:1", "", "")
	if _, err := dead.Ping(ctx, "x"); !IsErrorType(err, ErrNoConnection) {
		t.Fatalf("dead = %v", err)
	}
}

func TestEmptyArraysStayArrays(t *testing.T) {
	b, err := json.Marshal(SectionUpdateDTO{SessionGUID: "S", Letters: "A", Tables: []TableDTO{{SessionGUID: "S"}}})
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"Tables":[{`, `"Rounds":[]`} {
		if !strings.Contains(s, want) {
			t.Errorf("%s lacks %s", s, want)
		}
	}
	for _, absent := range []string{`"EventGuid"`, `"Name"`, `"AddedPlayers"`, `null`} {
		if strings.Contains(s, absent) {
			t.Errorf("%s has %s", s, absent)
		}
	}
	g, _ := json.Marshal(ScoringGroupDTO{IsDeleted: true})
	if !strings.Contains(string(g), `"Sections":[]`) {
		t.Errorf("deleted group: %s", g)
	}
}

func TestGUID(t *testing.T) {
	g := NewGUID()
	if !ValidGUID(g) || g == NewGUID() {
		t.Fatalf("NewGUID = %s", g)
	}
	for _, bad := range []string{"", "6d115af1abeb4462a299b1fe86274949", "6D115AF1-ABEB-4462-A299-B1FE86274949"} {
		if ValidGUID(bad) {
			t.Errorf("ValidGUID(%q)", bad)
		}
	}
}
