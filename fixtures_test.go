package dataconnector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// The golden fixtures of Bridge Systems' reference client are the
// compatibility contract of every client library. They are not part of this
// repository (they are LGPL): point BMDC_FIXTURES at the fixtures folder of a
// clone of github.com/BridgeSystems/Bridgemate-Data-Connector-Scoring-Program-Client,
// i.e. tools/DtoGenerator/fixtures. Without it these tests are skipped.
func fixturesDir(t *testing.T) string {
	dir := os.Getenv("BMDC_FIXTURES")
	if dir == "" {
		t.Skip("BMDC_FIXTURES not set")
	}
	return dir
}

// normalize parses JSON, expands the nested SerializedData and drops the
// properties whose value is null or "": the Data Connector reads a left-out
// property as its default, and this client leaves out empty optional strings.
func normalize(t *testing.T, raw []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("bad JSON %s: %v", raw, err)
	}
	return clean(v)
}

func clean(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			if s, ok := val.(string); ok && k == "SerializedData" && s != "" {
				var inner any
				if json.Unmarshal([]byte(s), &inner) == nil {
					val = inner
				}
			}
			if val == nil || val == "" {
				continue
			}
			out[k] = clean(val)
		}
		return out
	case []any:
		for i := range x {
			x[i] = clean(x[i])
		}
	}
	return v
}

// capture is a Data Connector that records the body of the last request and
// answers with the given response (or OK).
type capture struct {
	body     []byte
	response []byte
}

func (c *capture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.body, _ = io.ReadAll(r.Body)
	if c.response != nil {
		w.Write(c.response)
		return
	}
	var req Request
	json.Unmarshal(c.body, &req)
	json.NewEncoder(w).Encode(Response{RequestCommand: req.Command, DataType: DataOK})
}

func unmarshalData[T any](t *testing.T, req Request) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(req.SerializedData), &v); err != nil {
		t.Fatalf("SerializedData into %T: %v", v, err)
	}
	return v
}

// TestRequestFixtures decodes every request fixture into this package's types,
// sends it through the typed method and compares what went on the wire.
func TestRequestFixtures(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(fixturesDir(t), "requests", "*.json"))
	if len(files) == 0 {
		t.Fatal("no request fixtures")
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(name, func(t *testing.T) {
			want, _ := os.ReadFile(file)
			var req Request
			if err := json.Unmarshal(want, &req); err != nil {
				t.Fatal(err)
			}
			cap := &capture{}
			srv := httptest.NewServer(cap)
			defer srv.Close()
			c := New(srv.URL, req.ClubID, req.LicenceKey)
			ctx, s := context.Background(), req.SessionGUID

			var err error
			switch req.Command {
			case CmdPing:
				_, err = c.Ping(ctx, unmarshalData[string](t, req))
			case CmdInitializeEvent:
				_, err = c.InitializeEvent(ctx, unmarshalData[InitDTO](t, req))
			case CmdContinueEvent:
				_, err = c.ContinueEvent(ctx, unmarshalData[ContinueDTO](t, req))
			case CmdUpdateMovement:
				_, err = c.UpdateMovement(ctx, unmarshalData[SectionUpdateDTO](t, req))
			case CmdUpdateScoringGroups:
				err = c.UpdateScoringGroups(ctx, s, unmarshalData[[]ScoringGroupDTO](t, req))
			case CmdPutResults:
				err = c.PutResults(ctx, s, unmarshalData[[]ResultDTO](t, req))
			case CmdPutPlayerData:
				err = c.PutPlayerData(ctx, s, unmarshalData[[]PlayerDataDTO](t, req))
			case CmdPutParticipations:
				err = c.PutParticipations(ctx, s, unmarshalData[[]ParticipationDTO](t, req))
			case CmdPutHandrecords:
				err = c.PutHandrecords(ctx, s, unmarshalData[[]HandrecordDTO](t, req))
			case CmdPutBridgemate2Settings:
				err = c.PutBridgemate2Settings(ctx, s, unmarshalData[[]Bridgemate2SettingsDTO](t, req))
			case CmdPutBridgemate3Settings:
				err = c.PutBridgemate3Settings(ctx, s, unmarshalData[[]Bridgemate3SettingsDTO](t, req))
			case CmdPutTdCalls:
				err = c.PutTdCalls(ctx, s, unmarshalData[[]TdCallDTO](t, req))
			case CmdPollQueueForNewResults, CmdPollQueueForAllResults, CmdPollQueueForNewPlayerData,
				CmdPollQueueForAllPlayerData, CmdPollQueueForNewParticipations, CmdPollQueueForAllParticipations,
				CmdPollQueueForNewHandrecords, CmdPollQueueForAllHandrecords, CmdPollQueueForNewTdCalls,
				CmdPollQueueForAllTdCalls:
				// The capture answers OK, not the polled data type: only the request matters here.
				_, err = c.Do(ctx, req.Command, s, nil)
				cmdPollMethod(t, req.Command)
			case CmdAcceptResultQueueItems:
				err = c.AcceptResults(ctx, s, unmarshalData[int64](t, req))
			case CmdAcceptPlayerDataQueueItems:
				err = c.AcceptPlayerData(ctx, s, unmarshalData[int64](t, req))
			case CmdAcceptParticipantQueueItems:
				err = c.AcceptParticipations(ctx, s, unmarshalData[int64](t, req))
			case CmdAcceptHandrecordQueueItems:
				err = c.AcceptHandrecords(ctx, s, unmarshalData[int64](t, req))
			case CmdAcceptTdCallQueueItems:
				err = c.AcceptTdCalls(ctx, s, unmarshalData[int64](t, req))
			default:
				t.Fatalf("no method for %v", req.Command)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, w := normalize(t, cap.body), normalize(t, want); !reflect.DeepEqual(got, w) {
				g, _ := json.MarshalIndent(got, "", " ")
				ww, _ := json.MarshalIndent(w, "", " ")
				t.Errorf("wire mismatch\n got: %s\nwant: %s", g, ww)
			}
		})
	}
}

// cmdPollMethod checks that every poll command has a typed method (by name).
func cmdPollMethod(t *testing.T, cmd Command) {
	name := strings.Replace(cmd.String(), "PollQueueFor", "Poll", 1)
	if _, ok := reflect.TypeOf(&Client{}).MethodByName(name); !ok {
		t.Errorf("no method %s for %v", name, cmd)
	}
}

// TestResponseFixtures serves every response fixture and reads it with the
// typed method, then compares the decoded data with the fixture.
func TestResponseFixtures(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(fixturesDir(t), "responses", "*.json"))
	if len(files) == 0 {
		t.Fatal("no response fixtures")
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(name, func(t *testing.T) {
			raw, _ := os.ReadFile(file)
			var resp Response
			if err := json.Unmarshal(raw, &resp); err != nil {
				t.Fatal(err)
			}
			srv := httptest.NewServer(&capture{response: raw})
			defer srv.Close()
			c := New(srv.URL, "CLUB001", "LICENCE-KEY-123")
			ctx, s := context.Background(), resp.SessionGUID

			if resp.DataType == DataError {
				_, err := c.Do(ctx, resp.RequestCommand, s, nil)
				if !IsErrorType(err, resp.ErrorType) || !strings.Contains(err.Error(), resp.Message()) {
					t.Fatalf("error response read as %v", err)
				}
				return
			}
			var data any
			var err error
			check := func(b any, id int64, e error) {
				data, err = b, e
				if e == nil && id != resp.LastQueueItemID {
					t.Errorf("LastQueueItemID = %d, want %d", id, resp.LastQueueItemID)
				}
			}
			switch resp.RequestCommand {
			case CmdPollQueueForNewResults:
				b, e := c.PollNewResults(ctx, s)
				check(b.Items, b.LastQueueItemID, e)
			case CmdPollQueueForNewPlayerData:
				b, e := c.PollNewPlayerData(ctx, s)
				check(b.Items, b.LastQueueItemID, e)
			case CmdPollQueueForNewParticipations:
				b, e := c.PollNewParticipations(ctx, s)
				check(b.Items, b.LastQueueItemID, e)
			case CmdPollQueueForNewHandrecords:
				b, e := c.PollNewHandrecords(ctx, s)
				check(b.Items, b.LastQueueItemID, e)
			case CmdPollQueueForNewTdCalls:
				b, e := c.PollNewTdCalls(ctx, s)
				check(b.Items, b.LastQueueItemID, e)
			case CmdPing:
				var m string
				m, err = c.Ping(ctx, "")
				data = m
			default:
				_, err = c.Do(ctx, resp.RequestCommand, s, nil)
				data = resp.Message()
			}
			if err != nil {
				t.Fatal(err)
			}
			got, _ := json.Marshal(data)
			wantData := resp.SerializedData
			if _, isString := data.(string); isString {
				b, _ := json.Marshal(resp.Message())
				wantData = string(b)
			}
			if g, w := normalize(t, got), normalize(t, []byte(wantData)); !reflect.DeepEqual(g, w) {
				t.Errorf("decoded data mismatch\n got: %s\nwant: %s", got, wantData)
			}
		})
	}
}

// TestEmulatorSamples round-trips the sample events of Bridge Systems' Scoring
// Program Emulator (full pairs, individual and teams events) through this
// package's types: decoding refuses unknown properties, so a property missing
// here fails, and the re-encoded JSON must say the same. Point BMDC_SAMPLES at
// emulator/BridgeSystems.Bridgemate.DataConnectorClientEmulator/DTOs of a
// clone of the reference repository (the samples are not redistributable).
func TestEmulatorSamples(t *testing.T) {
	dir := os.Getenv("BMDC_SAMPLES")
	if dir == "" {
		t.Skip("BMDC_SAMPLES not set")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if len(files) == 0 {
		t.Fatal("no samples")
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			raw, _ := os.ReadFile(file)
			raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
			var v any = new(InitDTO)
			if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
				v = new([]ResultDTO)
			}
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if err := dec.Decode(v); err != nil {
				t.Fatalf("decode into %T: %v", v, err)
			}
			got, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			// The samples leave some defaults out and send some empty arrays:
			// compare the data, with every default value (null, "", 0, false,
			// []) the same as a left-out property.
			if g, w := dropDefaults(normalize(t, got)), dropDefaults(normalize(t, raw)); !reflect.DeepEqual(g, w) {
				t.Errorf("round trip changed the data: %s", firstDiff("", g, w))
			}
		})
	}
}

// firstDiff names the first place where got and want differ.
func firstDiff(path string, got, want any) string {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return fmt.Sprintf("%s: got %v, want an object", path, got)
		}
		keys := map[string]bool{}
		for k := range w {
			keys[k] = true
		}
		for k := range g {
			keys[k] = true
		}
		names := make([]string, 0, len(keys))
		for k := range keys {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			if !reflect.DeepEqual(g[k], w[k]) {
				return firstDiff(path+"."+k, g[k], w[k])
			}
		}
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return fmt.Sprintf("%s: got %v, want %d items", path, got, len(w))
		}
		for i := range w {
			if !reflect.DeepEqual(g[i], w[i]) {
				return firstDiff(fmt.Sprintf("%s[%d]", path, i), g[i], w[i])
			}
		}
	}
	return fmt.Sprintf("%s: got %v, want %v", path, got, want)
}

func dropDefaults(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			val = dropDefaults(val)
			switch d := val.(type) {
			case nil:
				continue
			case string:
				if d == "" {
					continue
				}
			case float64:
				if d == 0 {
					continue
				}
			case bool:
				if !d {
					continue
				}
			case []any:
				if len(d) == 0 {
					continue
				}
			}
			out[k] = val
		}
		return out
	case []any:
		for i := range x {
			x[i] = dropDefaults(x[i])
		}
	}
	return v
}
