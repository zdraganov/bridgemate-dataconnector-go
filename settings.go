package dataconnector

// Bridgemate2SettingsDTO holds the Bridgemate 2 settings of one section:
// PutBridgemate2Settings, or InitDTO.Bridgemate2Settings.
type Bridgemate2SettingsDTO struct {
	ShowResults                 bool                      `json:"ShowResults"`
	ShowOwnResult               bool                      `json:"ShowOwnResult"`
	RepeatResults               bool                      `json:"RepeatResults"`
	ShowPercentage              bool                      `json:"ShowPercentage"`
	GroupSections               bool                      `json:"GroupSections"` // ignored by BCS
	ScorePoints                 Bm2PointScorePerspective  `json:"ScorePoints"`
	EnterResultsMethod          ResultEntryMethod         `json:"EnterResultsMethod"`
	ShowPairNumbers             bool                      `json:"ShowPairNumbers"`
	IntermediateResults         bool                      `json:"IntermediateResults"` // send false
	AutopoweroffTime            int                       `json:"AutopoweroffTime"`    // seconds, 0-127
	VerificationTime            int                       `json:"VerificationTime"`    // seconds, at most 7
	ShowContract                Bm2ContractRepresentation `json:"ShowContract"`
	LeadCard                    bool                      `json:"LeadCard"`
	MaximumResults              int                       `json:"MaximumResults"` // 0 unlimited
	MemberNumbers               bool                      `json:"MemberNumbers"`
	MemberNumbersNoBlankEntry   bool                      `json:"MemberNumbersNoBlankEntry"`
	BoardOrderVerification      bool                      `json:"BoardOrderVerification"`
	HandRecordValidation        bool                      `json:"HandRecordValidation"` // ignored by BCS
	AutoShutDownBPC             bool                      `json:"AutoShutDownBPC"`
	BM2PINcode                  string                    `json:"BM2PINcode"` // required: four digits, e.g. "0000"
	BM2ConfirmNP                bool                      `json:"BM2ConfirmNP"`
	BM2RemainingBoards          bool                      `json:"BM2RemainingBoards"`
	BM2NextSeatings             bool                      `json:"BM2NextSeatings"`
	BM2ScoreRecap               bool                      `json:"BM2ScoreRecap"`
	BM2AutoShowScoreRecap       bool                      `json:"BM2AutoShowScoreRecap"`
	BM2ScoreCorrection          bool                      `json:"BM2ScoreCorrection"`
	BM2AutoBoardNumber          bool                      `json:"BM2AutoBoardNumber"`
	BM2FirstBoardManually       bool                      `json:"BM2FirstBoardManually"`
	BM2ValidateLeadCard         bool                      `json:"BM2ValidateLeadCard"`
	BM2ResultsOverview          Bm2ResultsOverview        `json:"BM2ResultsOverview"`
	BM2ShowPlayerNames          Bm2ShowPlayerNames        `json:"BM2ShowPlayerNames"`
	BM2Ranking                  Bm2ShowRanking            `json:"BM2Ranking"`
	BM2GameSummary              bool                      `json:"BM2GameSummary"`
	BM2SummaryPoints            Bm2SummaryPoint           `json:"BM2SummaryPoints"`
	BM2PairNumberEntry          Bm2PairNumberEntry        `json:"BM2PairNumberEntry"`
	BM2ResetFunctionKey         bool                      `json:"BM2ResetFunctionKey"`
	BM2RecordBidding            bool                      `json:"BM2RecordBidding"`     // send false
	BM2RecordPlay               bool                      `json:"BM2RecordPlay"`        // send false
	BM2ValidateRecording        bool                      `json:"BM2ValidateRecording"` // send false
	BM2ShowHands                bool                      `json:"BM2ShowHands"`         // set as BM2ViewHandRecord for older BCS
	NumberValidation            Bm2NumberValidation       `json:"NumberValidation"`     // send 0
	BM2NumberEntryEachRound     bool                      `json:"BM2NumberEntryEachRound"`
	BM2NumberEntryPreloadValues bool                      `json:"BM2NumberEntryPreloadValues"` // ignored by BCS
	BM2NameSource               Bm2NameSource             `json:"BM2NameSource"`               // ignored by BCS
	BM2ViewHandRecord           bool                      `json:"BM2ViewHandRecord"`
	BM2EnterHandRecord          bool                      `json:"BM2EnterHandRecord"`
	BM2EnterHandRecordWhen      Bm2EnterHandrecordWhen    `json:"BM2EnterHandRecordWhen"`
	BM2TextBasedNumber          bool                      `json:"BM2TextBasedNumber"` // ignored by BCS
	BM2TDCall                   bool                      `json:"BM2TDCall"`
	SessionGUID                 string                    `json:"SessionGuid"`
	SectionLetters              string                    `json:"SectionLetters"`
	ValidationMessages          []string                  `json:"ValidationMessages,omitempty"`
}

// Bm2PointScorePerspective: the sign of the score from NS or from declarer.
type Bm2PointScorePerspective int

const (
	Bm2FromNorthSouth Bm2PointScorePerspective = 0
	Bm2FromDeclarer   Bm2PointScorePerspective = 1
)

// ResultEntryMethod is how the tricks are entered, on a Bridgemate 2 or 3.
type ResultEntryMethod int

const (
	UpDownTricks   ResultEntryMethod = 0
	NumberOfTricks ResultEntryMethod = 1
	AmericanStyle  ResultEntryMethod = 2
)

// Bm2ContractRepresentation: suit symbols or letters.
type Bm2ContractRepresentation int

const (
	Bm2UseSymbols Bm2ContractRepresentation = 0
	Bm2UseLetter  Bm2ContractRepresentation = 1
)

// Bm2ResultsOverview is the layout of the results overview.
type Bm2ResultsOverview int

const (
	Bm2FrequencyList6Lines1Column  Bm2ResultsOverview = 0
	Bm2FrequencyList6Lines2Columns Bm2ResultsOverview = 1
	Bm2FrequencyList4Lines1Column  Bm2ResultsOverview = 2
	Bm2Traveler6Lines1Column       Bm2ResultsOverview = 3
	Bm2Traveler6Lines2Columns      Bm2ResultsOverview = 4
	Bm2Traveler4Lines1Column       Bm2ResultsOverview = 5
)

// Bm2ShowPlayerNames: if and when the names are shown at the start of a round.
type Bm2ShowPlayerNames int

const (
	Bm2NamesDoNotShow      Bm2ShowPlayerNames = 0
	Bm2NamesInAllRounds    Bm2ShowPlayerNames = 1
	Bm2NamesFirstRoundOnly Bm2ShowPlayerNames = 2
)

// Bm2ShowRanking: if and when the ranking is shown.
type Bm2ShowRanking int

const (
	Bm2RankingDoNotShow      Bm2ShowRanking = 0
	Bm2RankingAllRounds      Bm2ShowRanking = 1
	Bm2RankingAfterLastRound Bm2ShowRanking = 2
)

// Bm2SummaryPoint: what the game summary shows.
type Bm2SummaryPoint int

const (
	Bm2NoSummary   Bm2SummaryPoint = -1
	Bm2Matchpoints Bm2SummaryPoint = 0
	Bm2Percentage  Bm2SummaryPoint = 1
)

// Bm2PairNumberEntry: whether the declaring pair's number is entered.
type Bm2PairNumberEntry int

const (
	Bm2PairNumberNoEntry  Bm2PairNumberEntry = 0
	Bm2PairNumberOptional Bm2PairNumberEntry = 1
	Bm2PairNumberRequired Bm2PairNumberEntry = 2
)

// Bm2NumberValidation: whose rules validate a player number. Send 0.
type Bm2NumberValidation int

const (
	Bm2NoValidation Bm2NumberValidation = 0
	Bm2ACBL         Bm2NumberValidation = 1
	Bm2FFB          Bm2NumberValidation = 2
	Bm2ABF          Bm2NumberValidation = 3
	Bm2JCBL         Bm2NumberValidation = 4
)

// Bm2NameSource is ignored by BCS.
type Bm2NameSource int

const (
	Bm2PlayerNamesTable               Bm2NameSource = 0
	Bm2BMPlayerDB                     Bm2NameSource = 1
	Bm2NoExternalSource               Bm2NameSource = 2
	Bm2PlayerNamesTableThenBMPlayerDB Bm2NameSource = 3
)

// Bm2EnterHandrecordWhen: when players can enter a missing hand record.
type Bm2EnterHandrecordWhen int

const (
	Bm2AtEndOfRound Bm2EnterHandrecordWhen = 0
	Bm2AtEndOfBoard Bm2EnterHandrecordWhen = 1
	Bm2DoNotEnter   Bm2EnterHandrecordWhen = 2
)

// Bridgemate3SettingsDTO holds the Bridgemate 3 settings of one section:
// PutBridgemate3Settings, or InitDTO.Bridgemate3Settings. Most options are
// Disabled (0) / Enabled (1); see the constants for the others.
type Bridgemate3SettingsDTO struct {
	BM3ScreenBrightness            int                   `json:"BM3ScreenBrightness"` // required, 1-7
	BM3ScreenDimMode               int                   `json:"BM3ScreenDimMode"`    // 0-15, units of 5 s, 0 never
	BM3ScreenOffMode               int                   `json:"BM3ScreenOffMode"`    // 0-15, units of 5 s, 0 never
	BM3SleepMode                   int                   `json:"BM3SleepMode"`        // 0-120, units of 5 s
	BM3AudioVolume                 int                   `json:"BM3AudioVolume"`      // 0-7, not in use
	BM3Language                    Bm3Language           `json:"BM3Language"`
	BM3PINcode                     string                `json:"BM3PINcode"` // required: four digits
	BM3ConfirmNP                   int                   `json:"BM3ConfirmNP"`
	BM3TDCall                      int                   `json:"BM3TDCall"`
	BM3ResultMethod                ResultEntryMethod     `json:"BM3ResultMethod"`
	BM3BoardResultReentry          int                   `json:"BM3BoardResultReentry"`
	BM3LeadCardEntry               Bm3LeadCardEntry      `json:"BM3LeadCardEntry"`
	BM3PlayerNumberEntry           Bm3PlayerRegistration `json:"BM3PlayerNumberEntry"`
	BM3PlayerNumberEntryDuringPlay int                   `json:"BM3PlayerNumberEntryDuringPlay"`
	BM3PlayerNumberMandatory       int                   `json:"BM3PlayerNumberMandatory"`
	BM3StartingPositions           int                   `json:"BM3StartingPositions"`
	BM3PlayerView                  Bm3PlayerView         `json:"BM3PlayerView"`
	BM3Ranking                     Bm3RankingDisplay     `json:"BM3Ranking"`
	BM3NextSeatings                int                   `json:"BM3NextSeatings"`
	BM3ScoreRecap                  Bm3ScoreRecap         `json:"BM3ScoreRecap"`
	BM3ViewResults                 Bm3ViewResults        `json:"BM3ViewResults"`
	BM3SessionSummary              int                   `json:"BM3SessionSummary"`
	BM3ScoreColumn                 Bm3ScoreColumn        `json:"BM3ScoreColum"` // the wire name is misspelt
	BMViewPercentages              int                   `json:"BMViewPercentages"`
	BM3ViewHandrecord              int                   `json:"BM3ViewHandrecord"`
	BM3EnterHandrecord             Bm3EnterHandrecord    `json:"BM3EnterHandrecord"`
	SessionGUID                    string                `json:"SessionGuid"`
	SectionLetters                 string                `json:"SectionLetters"`
	ValidationMessages             []string              `json:"ValidationMessages,omitempty"`
}

// The two values of the Bridgemate 3 on/off options.
const (
	Disabled = 0
	Enabled  = 1
)

// Bm3Language is the language of a Bridgemate 3.
type Bm3Language int

const (
	Bm3English   Bm3Language = 0
	Bm3Dutch     Bm3Language = 1
	Bm3French    Bm3Language = 2
	Bm3German    Bm3Language = 3
	Bm3Italian   Bm3Language = 4
	Bm3Danish    Bm3Language = 5
	Bm3Spanish   Bm3Language = 6
	Bm3Norwegian Bm3Language = 7
	Bm3Polish    Bm3Language = 8
	Bm3Swedish   Bm3Language = 9
	Bm3Turkish   Bm3Language = 10
)

// Bm3LeadCardEntry: whether the lead is entered and checked against the deal.
type Bm3LeadCardEntry int

const (
	Bm3LeadDisabled                     Bm3LeadCardEntry = 0
	Bm3LeadNoValidation                 Bm3LeadCardEntry = 1
	Bm3LeadValidationMustComply         Bm3LeadCardEntry = 2
	Bm3LeadValidationAllowNonCompliance Bm3LeadCardEntry = 3
)

// Bm3PlayerRegistration: if and when players enter their numbers.
type Bm3PlayerRegistration int

const (
	Bm3RegistrationDisabled       Bm3PlayerRegistration = 0
	Bm3RegistrationFirstRoundOnly Bm3PlayerRegistration = 1
	Bm3RegistrationAllRounds      Bm3PlayerRegistration = 2
)

// Bm3PlayerView: North at the top or at the bottom.
type Bm3PlayerView int

const (
	Bm3NorthOnTop       Bm3PlayerView = 0
	Bm3NorthOnTheBottom Bm3PlayerView = 1
)

// Bm3RankingDisplay: when the ranking can be consulted.
type Bm3RankingDisplay int

const (
	Bm3RankingDisabled       Bm3RankingDisplay = 0
	Bm3RankingEndOfEachRound Bm3RankingDisplay = 1
	Bm3RankingEndOfSession   Bm3RankingDisplay = 2
	Bm3RankingAlways         Bm3RankingDisplay = 3
)

// Bm3ScoreRecap: when the round's scores can be consulted.
type Bm3ScoreRecap int

const (
	Bm3RecapDisabled         Bm3ScoreRecap = 0
	Bm3RecapAtEndOfRoundOnly Bm3ScoreRecap = 1
	Bm3RecapAlways           Bm3ScoreRecap = 2
)

// Bm3ViewResults: which results on the board are shown.
type Bm3ViewResults int

const (
	Bm3ResultsDisabled     Bm3ViewResults = 0
	Bm3ResultsOwnOnly      Bm3ViewResults = 1
	Bm3ResultsOwnAndOthers Bm3ViewResults = 2
	Bm3ResultsAtEndOfRound Bm3ViewResults = 3
)

// Bm3ScoreColumn: one score column (NS) or two (NS and EW).
type Bm3ScoreColumn int

const (
	Bm3NorthSouthOnly        Bm3ScoreColumn = 0
	Bm3NorthSouthAndEastWest Bm3ScoreColumn = 1
)

// Bm3EnterHandrecord: when players can enter a missing hand record.
type Bm3EnterHandrecord int

const (
	Bm3EnterHandrecordDisabled     Bm3EnterHandrecord = 0
	Bm3EnterHandrecordAtEndOfBoard Bm3EnterHandrecord = 1
	Bm3EnterHandrecordAtEndOfRound Bm3EnterHandrecord = 2
)
