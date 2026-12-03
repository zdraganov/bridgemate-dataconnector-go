package dataconnector

import "encoding/json"

// The data transfer objects, as the Data Connector developer's guide describes
// their JSON. Optional strings are left out when empty: a left-out property
// takes its default (null), and the Data Connector rejects some empty strings
// (an empty EventGuid, for one). ValidationMessages is never input.

// InitCommands is the sum of the actions in InitDTO.Commands and
// ContinueDTO.Commands.
type InitCommands int

const (
	InitStartBCS     InitCommands = 1   // always include
	InitReset        InitCommands = 2   // InitDTO only: create the event and reset the servers
	InitStartReading InitCommands = 4   // read from the Bridgemates and the Data Connector
	InitShowInApp    InitCommands = 8   // InitDTO only
	InitMinimize     InitCommands = 16  // start BCS minimized
	InitAutoShutdown InitCommands = 32  // shut BCS down when all results are processed
	InitLogDebug     InitCommands = 64  // BCS logs at level Debug
	InitClearData    InitCommands = 128 // clear all the Data Connector's data first, for every event
)

// InitDTO creates a new event: InitializeEvent.
type InitDTO struct {
	Commands              InitCommands             `json:"Commands"`
	EventGUID             string                   `json:"EventGuid,omitempty"` // required with more than one session
	ClubID                string                   `json:"ClubId,omitempty"`
	AlternativeDataFolder string                   `json:"AlternativeDataFolder,omitempty"`
	Sessions              []SessionDTO             `json:"Sessions"`
	PlayerData            []PlayerDataDTO          `json:"PlayerData,omitempty"`
	Participations        []ParticipationDTO       `json:"Participations,omitempty"`
	Handrecords           []HandrecordDTO          `json:"Handrecords,omitempty"`
	Bridgemate2Settings   []Bridgemate2SettingsDTO `json:"Bridgemate2Settings,omitempty"`
	Bridgemate3Settings   []Bridgemate3SettingsDTO `json:"Bridgemate3Settings,omitempty"`
	ValidationMessages    []string                 `json:"ValidationMessages,omitempty"`
}

// ContinueDTO makes BCS carry on with an event it knows: ContinueEvent.
// Reset (2) and ShowInApp (8) are not allowed in Commands.
type ContinueDTO struct {
	EventGUID             string       `json:"EventGuid"`
	ClubID                string       `json:"ClubId,omitempty"`
	Commands              InitCommands `json:"Commands"`
	AlternativeDataFolder string       `json:"AlternativeDataFolder,omitempty"`
	ValidationMessages    []string     `json:"ValidationMessages,omitempty"`
}

// AddSessionDTO adds a session to an existing event: AddSession.
type AddSessionDTO struct {
	EventGUID           string                   `json:"EventGuid"`
	ClubID              string                   `json:"ClubId,omitempty"`
	Session             SessionDTO               `json:"Session"`
	PlayerData          []PlayerDataDTO          `json:"PlayerData,omitempty"`
	Participations      []ParticipationDTO       `json:"Participations,omitempty"`
	Handrecords         []HandrecordDTO          `json:"Handrecords,omitempty"`
	Bridgemate2Settings []Bridgemate2SettingsDTO `json:"Bridgemate2Settings,omitempty"`
	Bridgemate3Settings []Bridgemate3SettingsDTO `json:"Bridgemate3Settings,omitempty"`
	ValidationMessages  []string                 `json:"ValidationMessages,omitempty"`
}

// SessionDTO is one session of an event.
type SessionDTO struct {
	ScoringGroups        []ScoringGroupDTO `json:"ScoringGroups"`
	EventGUID            string            `json:"EventGuid,omitempty"`
	SessionGUID          string            `json:"SessionGuid"`
	Name                 string            `json:"Name"`
	Year                 int               `json:"Year"`
	Month                int               `json:"Month"`
	Day                  int               `json:"Day"`
	Hour                 int               `json:"Hour"`
	Minute               int               `json:"Minute"`
	ShowInApp            bool              `json:"ShowInApp"`
	EWReturnHome         bool              `json:"EWReturnHome"`          // not supported
	PairsMoveAcrossField bool              `json:"PairsMoveAccrossField"` // not supported; the wire name is misspelt
	ValidationMessages   []string          `json:"ValidationMessages,omitempty"`
}

// ScoringMethod is how the sections of a scoring group are scored.
type ScoringMethod int

const (
	Matchpoints             ScoringMethod = 10
	ButlerIMPs2Weighted     ScoringMethod = 20 // average plus +2 IMPs, weighted datum
	ButlerIMPs2Omit10       ScoringMethod = 21 // datum with 10% of the scores omitted
	ButlerIMPs2Plain        ScoringMethod = 22 // datum without correction
	ButlerIMPs3Weighted     ScoringMethod = 25
	ButlerIMPs3Omit10       ScoringMethod = 26
	ButlerIMPs3Plain        ScoringMethod = 27
	CrossIMPsTotal2         ScoringMethod = 30
	CrossIMPsAverage2       ScoringMethod = 31
	CrossIMPsTotal3         ScoringMethod = 35
	CrossIMPsAverage3       ScoringMethod = 36
	TeamIMPs                ScoringMethod = 40
	VictoryPointsDiscrete   ScoringMethod = 50
	VictoryPointsContinuous ScoringMethod = 51
	BoardAMatch             ScoringMethod = 60
	Patton                  ScoringMethod = 70
)

// ScoringGroupDTO is a set of sections scored together as one field.
type ScoringGroupDTO struct {
	SessionGUID        string        `json:"SessionGuid"`
	ClubID             string        `json:"ClubId,omitempty"`
	Sections           []SectionDTO  `json:"Sections"`
	ScoringGroupNumber int           `json:"ScoringGroupNumber"`
	ScoringMethod      ScoringMethod `json:"ScoringMethod"`
	Name               string        `json:"Name,omitempty"`
	IsDeleted          bool          `json:"IsDeleted"`
	ValidationMessages []string      `json:"ValidationMessages,omitempty"`
}

// MarshalJSON sends Sections as an array, also when it is empty.
func (g ScoringGroupDTO) MarshalJSON() ([]byte, error) {
	type plain ScoringGroupDTO
	if g.Sections == nil {
		g.Sections = []SectionDTO{}
	}
	return json.Marshal(plain(g))
}

// Winners is 1 (one winner) or 2 (two winners: NS and EW numbered apart).
type Winners int

const (
	OneWinner  Winners = 1
	TwoWinners Winners = 2
)

// GameType is pairs, individual or teams; not the scoring method.
type GameType int

const (
	GamePairs      GameType = 10
	GameIndividual GameType = 20
	GameTeams      GameType = 30
)

// SectionDTO is the movement of one section.
type SectionDTO struct {
	SessionGUID                  string     `json:"SessionGuid"`
	ScoringGroupNumber           int        `json:"ScoringGroupNumber"`
	Letters                      string     `json:"Letters"` // A-Z, AA-ZZ or AAA-ZZZ
	Name                         string     `json:"Name,omitempty"`
	Winners                      Winners    `json:"Winners"`
	GameType                     GameType   `json:"GameType"`
	EWMoveBeforePlay             int        `json:"EWMoveBeforePlay"` // not supported; leave 0
	MissingPair                  int        `json:"MissingPair"`      // information only
	KeepBridgematesAlive         bool       `json:"KeepBridgematesAlive"`
	IsCombiSection               bool       `json:"IsCombiSection"`
	NorthSouthPairSectionLetters string     `json:"NorthSouthPairSectionLetters,omitempty"`
	EastWestPairSectionLetters   string     `json:"EastWestPairSectionLetters,omitempty"`
	HasExplicitParticipations    bool       `json:"HasExplicitParticipations"`
	Tables                       []TableDTO `json:"Tables"`
	ValidationMessages           []string   `json:"ValidationMessages,omitempty"`
}

// MarshalJSON sends Tables as an array, also when it is empty.
func (s SectionDTO) MarshalJSON() ([]byte, error) {
	type plain SectionDTO
	if s.Tables == nil {
		s.Tables = []TableDTO{}
	}
	return json.Marshal(plain(s))
}

// SectionUpdateDTO changes, adds or deletes a section: UpdateMovement.
// Tables always holds the complete movement after the update.
type SectionUpdateDTO struct {
	SessionGUID                  string             `json:"SessionGuid"`
	ClubID                       string             `json:"ClubId,omitempty"` // the client fills it in
	ScoringGroupNumber           int                `json:"ScoringGroupNumber"`
	ScoringGroupScoringMethod    ScoringMethod      `json:"ScoringGroupScoringMethod"`
	Letters                      string             `json:"Letters"`
	Name                         string             `json:"Name,omitempty"`
	Winners                      Winners            `json:"Winners"`
	GameType                     GameType           `json:"GameType"`
	EWMoveBeforePlay             int                `json:"EWMoveBeforePlay"`
	MissingPair                  int                `json:"MissingPair"`
	KeepBridgematesAlive         bool               `json:"KeepBridgematesAlive"`
	IsCombiSection               bool               `json:"IsCombiSection"`
	NorthSouthPairSectionLetters string             `json:"NorthSouthPairSectionLetters,omitempty"`
	EastWestPairSectionLetters   string             `json:"EastWestPairSectionLetters,omitempty"`
	IsDeleted                    bool               `json:"IsDeleted"`
	AddedPlayers                 []PlayerDataDTO    `json:"AddedPlayers,omitempty"`
	HasExplicitParticipations    bool               `json:"HasExplicitParticipations"`
	Participations               []ParticipationDTO `json:"Participations,omitempty"`
	Tables                       []TableDTO         `json:"Tables"`
	ValidationMessages           []string           `json:"ValidationMessages,omitempty"`
}

// MarshalJSON sends Tables as an array, also when it is empty.
func (s SectionUpdateDTO) MarshalJSON() ([]byte, error) {
	type plain SectionUpdateDTO
	if s.Tables == nil {
		s.Tables = []TableDTO{}
	}
	return json.Marshal(plain(s))
}

// ConnectionMode is how a Bridgemate 3 talks to its server.
type ConnectionMode int

const (
	ConnectionOnline  ConnectionMode = 0
	ConnectionOffline ConnectionMode = 1
)

// TableDTO is one table of a section with its rounds.
type TableDTO struct {
	SessionGUID          string         `json:"SessionGuid"`
	SectionLetters       string         `json:"SectionLetters"`
	TableNumber          int            `json:"TableNumber"`
	ConnectionMode       ConnectionMode `json:"ConnectionMode"` // Bridgemate 3 only
	KeepBridgematesAlive bool           `json:"KeepBridgematesAlive"`
	Rounds               []RoundDTO     `json:"Rounds"`
	ValidationMessages   []string       `json:"ValidationMessages,omitempty"`
}

// MarshalJSON sends Rounds as an array, also when it is empty: null is refused.
func (t TableDTO) MarshalJSON() ([]byte, error) {
	type plain TableDTO
	if t.Rounds == nil {
		t.Rounds = []RoundDTO{}
	}
	return json.Marshal(plain(t))
}

// RoundDTO is one round at one table. A zero pair is a sit-out; both zero is
// an empty table; the board numbers are then 0.
type RoundDTO struct {
	SessionGUID              string   `json:"SessionGuid"`
	SectionLetters           string   `json:"SectionLetters"`
	TableNumber              int      `json:"TableNumber"`
	RoundNumber              int      `json:"RoundNumber"`
	LowBoardNumber           int      `json:"LowBoardNumber"`
	HighBoardNumber          int      `json:"HighBoardNumber"`
	PairNS                   int      `json:"PairNS"`
	PairEW                   int      `json:"PairEW"`
	TeamNS                   int      `json:"TeamNS"`
	TeamEW                   int      `json:"TeamEW"`
	MatesTableSectionLetters string   `json:"MatesTableSectionLetters,omitempty"`
	MatesTableTableNumber    int      `json:"MatesTableTableNumber"`
	MatesTableRoundNumber    int      `json:"MatesTableRoundNumber"`
	Updated                  bool     `json:"Updated"` // not for scoring programs
	ValidationMessages       []string `json:"ValidationMessages,omitempty"`
}

// PlayerDataDTO is a player who may play in a session.
type PlayerDataDTO struct {
	SessionGUID        string   `json:"SessionGuid"`
	ClubID             string   `json:"ClubId,omitempty"`
	PlayerNumber       string   `json:"PlayerNumber"`
	FirstName          string   `json:"FirstName,omitempty"`
	LastName           string   `json:"LastName"`
	CountryCode        string   `json:"CountryCode,omitempty"`
	ValidationMessages []string `json:"ValidationMessages,omitempty"`
}

// Direction is a seat at the table.
type Direction int

const (
	DirectionNone  Direction = 0
	DirectionNorth Direction = 1
	DirectionEast  Direction = 2
	DirectionSouth Direction = 3
	DirectionWest  Direction = 4
)

// ParticipationDTO puts a player in a seat. Identify the player by
// PlayerNumber or by name, never both.
type ParticipationDTO struct {
	SessionGUID        string    `json:"SessionGuid"`
	SectionLetters     string    `json:"SectionLetters"`
	TableNumber        int       `json:"TableNumber"`
	Direction          Direction `json:"Direction"`
	RoundNumber        int       `json:"RoundNumber"` // 0 or 1: the first round
	PlayerNumber       string    `json:"PlayerNumber,omitempty"`
	IsPlayerSwap       bool      `json:"IsPlayerSwap"` // set by BCS only
	IsRemoval          bool      `json:"IsRemoval"`    // set by BCS only
	FirstName          string    `json:"FirstName,omitempty"`
	LastName           string    `json:"LastName,omitempty"`
	CountryCode        string    `json:"CountryCode,omitempty"`
	ValidationMessages []string  `json:"ValidationMessages,omitempty"`
}

// ScoringDirection is the side a result counts for.
type ScoringDirection int

const (
	ScoringNS   ScoringDirection = 1
	ScoringEW   ScoringDirection = 2
	ScoringBoth ScoringDirection = 3
)

// Level codes of a ResultDTO other than a contract level 1-7. For the
// artificial scores the first is for the side of ScoringDirection (NS with
// ScoringBoth), the second for its opponents.
const (
	LevelPass             = 0
	LevelAvgMinusAvgMinus = -1
	LevelAvgMinusAvg      = -2
	LevelAvgMinusAvgPlus  = -3
	LevelAvgAvgMinus      = -4
	LevelAvgAvg           = -5
	LevelAvgAvgPlus       = -6
	LevelAvgPlusAvgMinus  = -7
	LevelAvgPlusAvg       = -8
	LevelAvgPlusAvgPlus   = -9
	LevelNotPlayed        = -10
)

// Denomination of a contract.
type Denomination int

const (
	DenominationNone     Denomination = 0
	DenominationClubs    Denomination = 1
	DenominationDiamonds Denomination = 2
	DenominationHearts   Denomination = 3
	DenominationSpades   Denomination = 4
	DenominationNoTrump  Denomination = 5
)

// Suit of a lead card: Clubs 1 to Spades 4, 0 when there is none.
type Suit int

const (
	SuitNone     Suit = 0
	SuitClubs    Suit = 1
	SuitDiamonds Suit = 2
	SuitHearts   Suit = 3
	SuitSpades   Suit = 4
)

// ResultDTO is the result of one board in one round at one table.
type ResultDTO struct {
	SessionGUID        string           `json:"SessionGuid"`
	SectionLetters     string           `json:"SectionLetters"`
	TableNumber        int              `json:"TableNumber"`
	RoundNumber        int              `json:"RoundNumber"`
	BoardNumber        int              `json:"BoardNumber"`
	ScoringDirection   ScoringDirection `json:"ScoringDirection"`
	IsDeleted          bool             `json:"IsDeleted"`
	PairNorthSouth     int              `json:"PairNorthSouth"`
	PairEastWest       int              `json:"PairEastWest"`
	DeclaringPair      int              `json:"DeclaringPair"`
	DeclarerDirection  Direction        `json:"DeclarerDirection"`
	Level              int              `json:"Level"` // 1-7, or one of the Level codes
	Denomination       Denomination     `json:"Denomination"`
	Stake              int              `json:"Stake"` // 0, 1 doubled, 2 redoubled
	TotalTricks        int              `json:"TotalTricks"`
	LeadCardRank       int              `json:"LeadCardRank"` // 0 none, 2-10, 11 J, 12 Q, 13 K, 14 A
	LeadCardSuit       Suit             `json:"LeadCardSuit"`
	ValidationMessages []string         `json:"ValidationMessages,omitempty"`
}

// HandrecordDTO is the deal of one board for a scoring group. Each holding is
// the cards of one suit in one hand, "AKQJT98765432" order, "" for a void.
// The holdings are always sent: null is refused.
type HandrecordDTO struct {
	SessionGUID              string   `json:"SessionGuid"`
	ScoringGroupNumber       int      `json:"ScoringGroupNumber"`
	SectionLetters           string   `json:"SectionLetters"`
	BoardNumber              int      `json:"BoardNumber"`
	NorthClubs               string   `json:"NorthClubs"`
	NorthDiamonds            string   `json:"NorthDiamonds"`
	NorthHearts              string   `json:"NorthHearts"`
	NorthSpades              string   `json:"NorthSpades"`
	EastClubs                string   `json:"EastClubs"`
	EastDiamonds             string   `json:"EastDiamonds"`
	EastHearts               string   `json:"EastHearts"`
	EastSpades               string   `json:"EastSpades"`
	SouthClubs               string   `json:"SouthClubs"`
	SouthDiamonds            string   `json:"SouthDiamonds"`
	SouthHearts              string   `json:"SouthHearts"`
	SouthSpades              string   `json:"SouthSpades"`
	WestClubs                string   `json:"WestClubs"`
	WestDiamonds             string   `json:"WestDiamonds"`
	WestHearts               string   `json:"WestHearts"`
	WestSpades               string   `json:"WestSpades"`
	HasHandEvaluationData    bool     `json:"HasHandEvaluationData"`
	DoubleDummyNorthClubs    int      `json:"DoubleDummyNorthClubs"`
	DoubleDummyNorthDiamonds int      `json:"DoubleDummyNorthDiamonds"`
	DoubleDummyNorthHearts   int      `json:"DoubleDummyNorthHearts"`
	DoubleDummyNorthSpades   int      `json:"DoubleDummyNorthSpades"`
	DoubleDummyNorthNoTrump  int      `json:"DoubleDummyNorthNoTrump"`
	DoubleDummyEastClubs     int      `json:"DoubleDummyEastClubs"`
	DoubleDummyEastDiamonds  int      `json:"DoubleDummyEastDiamonds"`
	DoubleDummyEastHearts    int      `json:"DoubleDummyEastHearts"`
	DoubleDummyEastSpades    int      `json:"DoubleDummyEastSpades"`
	DoubleDummyEastNoTrump   int      `json:"DoubleDummyEastNoTrump"`
	DoubleDummySouthClubs    int      `json:"DoubleDummySouthClubs"`
	DoubleDummySouthDiamonds int      `json:"DoubleDummySouthDiamonds"`
	DoubleDummySouthHearts   int      `json:"DoubleDummySouthHearts"`
	DoubleDummySouthSpades   int      `json:"DoubleDummySouthSpades"`
	DoubleDummySouthNoTrump  int      `json:"DoubleDummySouthNoTrump"`
	DoubleDummyWestClubs     int      `json:"DoubleDummyWestClubs"`
	DoubleDummyWestDiamonds  int      `json:"DoubleDummyWestDiamonds"`
	DoubleDummyWestHearts    int      `json:"DoubleDummyWestHearts"`
	DoubleDummyWestSpades    int      `json:"DoubleDummyWestSpades"`
	DoubleDummyWestNoTrump   int      `json:"DoubleDummyWestNoTrump"`
	ValidationMessages       []string `json:"ValidationMessages,omitempty"`
}

// TdCallStatus is how far a TD call has been handled.
type TdCallStatus int

const (
	TdCallLaunched   TdCallStatus = 1
	TdCallInProgress TdCallStatus = 2
	TdCallResolved   TdCallStatus = 3
	TdCallDeferred   TdCallStatus = 4
)

// TdCallDTO is a call for the director, identified by section, table and round.
type TdCallDTO struct {
	SessionGUID        string       `json:"SessionGuid"`
	SectionLetters     string       `json:"SectionLetters"`
	TableNumber        int          `json:"TableNumber"`
	RoundNumber        int          `json:"RoundNumber"`
	Hour               int          `json:"Hour"`
	Minute             int          `json:"Minute"`
	Status             TdCallStatus `json:"Status"`
	ValidationMessages []string     `json:"ValidationMessages,omitempty"`
}

// ManageCommand is the Command of a BCSManagementRequestDTO. The queries
// GetRunningSessions, GetScoringFileLocation and GetDataConnectorFileLocation
// can be added up; ShutDownNow and GetAllSessionsInformation go alone.
type ManageCommand int

const (
	ManageShutDownNow                  ManageCommand = 1
	ManageGetRunningSessions           ManageCommand = 2
	ManageGetScoringFileLocation       ManageCommand = 4
	ManageGetAllSessionsInformation    ManageCommand = 8
	ManageGetDataConnectorFileLocation ManageCommand = 16
)

// BCSManagementRequestDTO is the data of ManageBCS.
type BCSManagementRequestDTO struct {
	Command            ManageCommand `json:"Command"`
	ValidationMessages []string      `json:"ValidationMessages,omitempty"`
}

// BCSManagementResponseDTO answers the ManageBCS queries.
type BCSManagementResponseDTO struct {
	EventGUID             string           `json:"EventGuid"`
	SessionInformation    []SessionInfoDTO `json:"SessionInformation"`
	IsRunning             bool             `json:"IsRunning"`
	ScoringFilePath       string           `json:"ScoringFilePath"`
	DataConnectorFilePath string           `json:"DataConnectorFilePath"`
	ValidationMessages    []string         `json:"ValidationMessages,omitempty"`
}

// SessionInfoDTO describes a session BCS runs or knows.
type SessionInfoDTO struct {
	EventGUID        string           `json:"EventGuid"`
	SessionGUID      string           `json:"SessionGuid"`
	SessionName      string           `json:"SessionName"`
	SessionDateTime  string           `json:"SessionDateTime"` // ISO 8601, e.g. 2024-06-12T19:30:00
	HasBeenProcessed bool             `json:"HasBeenProcessed"`
	Sections         []SectionInfoDTO `json:"Sections"`
}

// SectionInfoDTO describes a section of a SessionInfoDTO.
type SectionInfoDTO struct {
	SectionName        string `json:"SectionName"`
	SectionLetters     string `json:"SectionLetters"`
	ScoringGroupNumber int    `json:"ScoringGroupNumber"`
	NumberOfTables     int    `json:"NumberOfTables"`
}
