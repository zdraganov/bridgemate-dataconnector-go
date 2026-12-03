// Package dataconnector is a client for the Bridgemate Data Connector, the
// interface through which a scoring program exchanges data with Bridgemate
// Control Software (BCS) 5.
//
// The Data Connector runs on the Windows computer that runs BCS. Over http it
// can be reached from the same computer or, once "Local network hosting" is
// switched on in BCS, from any computer on the local network, so the scoring
// program itself can run on any operating system.
//
// Every exchange is one request and one response, both JSON. The data that
// goes with a request is itself JSON, carried as a string in the request's
// SerializedData property; responses are built the same way. Client takes
// care of both layers.
package dataconnector

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// Command tells the Data Connector what to do with a request.
type Command int

const (
	CmdConnect                       Command = 1 // named pipes only
	CmdDisconnect                    Command = 3 // named pipes only
	CmdPing                          Command = 4
	CmdInitializeEvent               Command = 5
	CmdUpdateMovement                Command = 6
	CmdAddSession                    Command = 7
	CmdUpdateScoringGroups           Command = 8
	CmdPutResults                    Command = 10
	CmdPutPlayerData                 Command = 11
	CmdPutParticipations             Command = 12
	CmdPutHandrecords                Command = 13
	CmdPutBridgemate2Settings        Command = 14
	CmdPutBridgemate3Settings        Command = 15
	CmdPollQueueForNewResults        Command = 19
	CmdPollQueueForNewPlayerData     Command = 20
	CmdPollQueueForNewParticipations Command = 21
	CmdPollQueueForNewHandrecords    Command = 22
	CmdPollQueueForAllResults        Command = 23
	CmdPollQueueForAllPlayerData     Command = 24
	CmdPollQueueForAllParticipations Command = 25
	CmdPollQueueForAllHandrecords    Command = 26
	CmdAcceptResultQueueItems        Command = 27
	CmdAcceptPlayerDataQueueItems    Command = 28
	CmdAcceptParticipantQueueItems   Command = 29
	CmdAcceptHandrecordQueueItems    Command = 30
	CmdContinueEvent                 Command = 31
	CmdGetMovement                   Command = 32
	CmdGetAllMovements               Command = 33
	CmdManageBCS                     Command = 34
	CmdClearData                     Command = 35
	CmdPollQueueForNewTdCalls        Command = 36
	CmdPollQueueForAllTdCalls        Command = 37
	CmdAcceptTdCallQueueItems        Command = 38
	CmdPutTdCalls                    Command = 39
)

var commandNames = map[Command]string{
	CmdConnect: "Connect", CmdDisconnect: "Disconnect", CmdPing: "Ping",
	CmdInitializeEvent: "InitializeEvent", CmdUpdateMovement: "UpdateMovement", CmdAddSession: "AddSession",
	CmdUpdateScoringGroups: "UpdateScoringGroups", CmdPutResults: "PutResults", CmdPutPlayerData: "PutPlayerData",
	CmdPutParticipations: "PutParticipations", CmdPutHandrecords: "PutHandrecords",
	CmdPutBridgemate2Settings: "PutBridgemate2Settings", CmdPutBridgemate3Settings: "PutBridgemate3Settings",
	CmdPollQueueForNewResults: "PollQueueForNewResults", CmdPollQueueForNewPlayerData: "PollQueueForNewPlayerData",
	CmdPollQueueForNewParticipations: "PollQueueForNewParticipations", CmdPollQueueForNewHandrecords: "PollQueueForNewHandrecords",
	CmdPollQueueForAllResults: "PollQueueForAllResults", CmdPollQueueForAllPlayerData: "PollQueueForAllPlayerData",
	CmdPollQueueForAllParticipations: "PollQueueForAllParticipations", CmdPollQueueForAllHandrecords: "PollQueueForAllHandrecords",
	CmdAcceptResultQueueItems: "AcceptResultQueueItems", CmdAcceptPlayerDataQueueItems: "AcceptPlayerDataQueueItems",
	CmdAcceptParticipantQueueItems: "AcceptParticipantQueueItems", CmdAcceptHandrecordQueueItems: "AcceptHandrecordQueueItems",
	CmdContinueEvent: "ContinueEvent", CmdGetMovement: "GetMovement", CmdGetAllMovements: "GetAllMovements",
	CmdManageBCS: "ManageBCS", CmdClearData: "ClearData", CmdPollQueueForNewTdCalls: "PollQueueForNewTdCalls",
	CmdPollQueueForAllTdCalls: "PollQueueForAllTdCalls", CmdAcceptTdCallQueueItems: "AcceptTdCallQueueItems",
	CmdPutTdCalls: "PutTdCalls",
}

func (c Command) String() string {
	if n, ok := commandNames[c]; ok {
		return n
	}
	return "Command(" + itoa(int(c)) + ")"
}

// DataType tells what the SerializedData of a response holds.
type DataType int

const (
	DataNone            DataType = 0 // a message; e.g. an empty array was sent
	DataOK              DataType = 1
	DataPaused          DataType = 2 // not in use
	DataWarning         DataType = 3 // the request was not needed; see ErrorType
	DataError           DataType = 4 // the request failed; see ErrorType
	DataPlayerData      DataType = 10
	DataParticipations  DataType = 11
	DataResults         DataType = 12
	DataHandrecords     DataType = 13
	DataMovement        DataType = 14
	DataSessions        DataType = 16 // the answer to GetAllMovements
	DataEventInfo       DataType = 17
	DataAllSessionsInfo DataType = 18
	DataTdCalls         DataType = 21
)

// ErrorType tells why a request failed (DataType Error) or was not needed
// (DataType Warning).
type ErrorType int

const (
	ErrNone              ErrorType = 0
	ErrBusy              ErrorType = 1 // still handling a previous request or starting up: try again
	ErrNoData            ErrorType = 2
	ErrNoUpdates         ErrorType = 3
	ErrMovement          ErrorType = 4
	ErrValidation        ErrorType = 5
	ErrEntryUnknown      ErrorType = 6
	ErrException         ErrorType = 7
	ErrNotImplemented    ErrorType = 8
	ErrEmptyResponse     ErrorType = 9
	ErrNoConnection      ErrorType = 10 // produced by the client: the Data Connector cannot be reached
	ErrTimeOut           ErrorType = 11 // try again
	ErrWrongDataType     ErrorType = 12
	ErrUnexpectedCommand ErrorType = 13
	ErrUnknown           ErrorType = 14
)

var errorTypeNames = [...]string{"None", "Busy", "NoData", "NoUpdates", "Movement", "Validation", "EntryUnknown",
	"Exception", "NotImplemented", "EmptyResponse", "NoConnection", "TimeOut", "WrongDataType", "UnexpectedCommand", "Unknown"}

func (e ErrorType) String() string {
	if e >= 0 && int(e) < len(errorTypeNames) {
		return errorTypeNames[e]
	}
	return "ErrorType(" + itoa(int(e)) + ")"
}

// Request is the envelope of every request: the ScoringProgramRequest.
type Request struct {
	Command        Command `json:"Command"`
	ClubID         string  `json:"ClubId"`
	LicenceKey     string  `json:"LicenceKey"`
	SessionGUID    string  `json:"SessionGuid"`
	SerializedData string  `json:"SerializedData"`
}

// Response is the envelope of every response: the ScoringProgramResponse.
type Response struct {
	RequestCommand  Command   `json:"RequestCommand"`
	DataType        DataType  `json:"DataType"`
	LastQueueItemID int64     `json:"LastQueueItemId"`
	ErrorType       ErrorType `json:"ErrorType"`
	SessionGUID     string    `json:"SessionGuid"`
	SerializedData  string    `json:"SerializedData"`
}

// Message returns SerializedData read as a message: a JSON string. When it is
// not one, the raw text is returned.
func (r *Response) Message() string {
	var s string
	if err := json.Unmarshal([]byte(r.SerializedData), &s); err == nil {
		return s
	}
	return r.SerializedData
}

// Error is a request that failed: an Error response of the Data Connector,
// or a failure of the client (ErrNoConnection, ErrUnexpectedCommand,
// ErrWrongDataType, ErrEmptyResponse).
type Error struct {
	Command Command
	Type    ErrorType
	Message string // meant for the developer and the log, not for the end user
	Err     error  // the underlying transport error, if any
}

func (e *Error) Error() string {
	s := "dataconnector: " + e.Command.String() + ": " + e.Type.String()
	if e.Message != "" {
		s += ": " + e.Message
	}
	if e.Err != nil {
		s += ": " + e.Err.Error()
	}
	return s
}

func (e *Error) Unwrap() error { return e.Err }

// Retryable reports whether the same request may succeed when sent again.
func (e *Error) Retryable() bool {
	return e.Type == ErrBusy || e.Type == ErrTimeOut || e.Type == ErrNoConnection
}

// NewGUID returns a new random guid in the format the Data Connector wants:
// 32 characters, digits and capital letters A to F.
func NewGUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80
	return strings.ToUpper(hex.EncodeToString(b[:]))
}

// ValidGUID reports whether s is a guid in the Data Connector's format.
func ValidGUID(s string) bool {
	if len(s) != 32 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
