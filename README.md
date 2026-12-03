# bridgemate-dataconnector-go

A Go client for the **Bridgemate Data Connector**, the interface through which a bridge scoring program
exchanges data with Bridgemate Control Software (BCS) 5: movements, players, seating, hand records and
settings go to the Bridgemates; results, player registrations, hand records and TD calls come back.

The Data Connector runs on the Windows computer that runs BCS. Over http it can be reached from the same
computer or, with *Local network hosting* switched on in BCS, from any computer on the local network. So
with this client the scoring program can run on Linux, macOS, a Raspberry Pi or Windows; only BCS needs
Windows.

This is an independent client written from the protocol as Bridge Systems documents it in their
[developer's guide](https://github.com/BridgeSystems/Bridgemate-Data-Connector-Scoring-Program-Client/blob/master/Documentation/MD/index.md).
It is not made or supported by Bridge Systems BV. Their reference client is in .NET, with ports in Java,
PHP and Python.

## Requirements

- **BCS 5** with the Data Connector. The classic BCS 4 doesn't have it. The guide names the Bridgemate 2,
  Bridgemate 3 and the Bridgemate App; the older Bridgemate Pro servers are not mentioned. For those, scoring
  programs still exchange a `.bws` database with BCS.
- For a scoring program on another computer: in BCS, *Options, Advanced, Data connector, Local network
  hosting*, and allow inbound TCP on the port (default 5079) through the Windows firewall.
- The club's id and licence key. They are sent with every request. The current Data Connector doesn't check
  them, but a future version will.

## Use

```go
import dc "github.com/zdraganov/bridgemate-dataconnector-go"

c := dc.New("http://192.168.1.50:5079", clubID, licenceKey)

version, err := c.Version(ctx) // "Bridgemate dataconnector service version ..."

// Start an event: sessions, scoring groups, sections, tables and rounds,
// optionally players, seating, hand records and Bridgemate settings.
_, err = c.InitializeEvent(ctx, dc.InitDTO{
	Commands: dc.InitStartBCS | dc.InitReset | dc.InitStartReading,
	Sessions: []dc.SessionDTO{session},
	PlayerData: players,
})

// While play goes on: poll, process, accept. Items not accepted come back
// with the next poll, so nothing is lost when the program stops in between.
batch, err := c.PollNewResults(ctx, sessionGUID)
for _, r := range batch.Items {
	// store r
}
err = c.AcceptResults(ctx, sessionGUID, batch.LastQueueItemID)
```

Every command of the guide has a method:

| | |
| --- | --- |
| Events | `InitializeEvent`, `ContinueEvent`, `AddSession` |
| Sending | `UpdateMovement`, `UpdateScoringGroups`, `PutResults`, `PutPlayerData`, `PutParticipations`, `PutHandrecords`, `PutBridgemate2Settings`, `PutBridgemate3Settings`, `PutTdCalls` |
| Polling | `PollNew…` / `PollAll…` and `Accept…` for results, player data, participations, hand records and TD calls |
| Movements | `GetMovement`, `GetAllMovements` |
| Management | `ManageBCS`, `ClearData`, `Ping`, `Version` |

`Do` sends any request as is, for commands a newer Data Connector may add.

An Error response comes back as an `*dc.Error` with the Data Connector's `ErrorType` (`ErrValidation`,
`ErrMovement`, `ErrBusy`, ...) and its message. `Retryable()` tells Busy and TimeOut apart. A Warning
response is not an error; `UpdateMovement` reports NoUpdates as `MovementUpdate.NoUpdates`.

### On the wire

- Requests go straight to the Data Connector, never through a system proxy, as the guide requires.
- Optional strings are left out when empty (the Data Connector reads them as null and rejects some empty
  strings, like an empty `EventGuid`). `Tables`, `Rounds` and `Sections` are always sent as arrays.
- Guids are 32 characters, digits and capitals A to F: `dc.NewGUID()` makes one, `dc.ValidGUID` checks one.
- The client does no validation of its own. The Data Connector validates every request and says what is
  wrong.

## bmdc

A small command to check a setup from any computer on the venue's network:

```
go install github.com/zdraganov/bridgemate-dataconnector-go/cmd/bmdc@latest

bmdc -url http://192.168.1.50:5079 version
bmdc -url http://192.168.1.50:5079 running              # the event and sessions BCS runs
bmdc -url http://192.168.1.50:5079 results <session>    # all results so far (not accepted)
```

`BMDC_URL`, `BMDC_CLUB` and `BMDC_KEY` stand in for the flags.

## Tests

`go test ./...` runs against a fake Data Connector. The golden request and response fixtures of Bridge
Systems' reference client, the compatibility contract of every client library, are checked when
`BMDC_FIXTURES` points at them:

```
git clone --depth 1 https://github.com/BridgeSystems/Bridgemate-Data-Connector-Scoring-Program-Client /tmp/bmdc-ref
BMDC_FIXTURES=/tmp/bmdc-ref/tools/DtoGenerator/fixtures \
BMDC_SAMPLES=/tmp/bmdc-ref/emulator/BridgeSystems.Bridgemate.DataConnectorClientEmulator/DTOs \
go test ./...
```

Each request fixture is decoded into this package's types, sent through the typed method and compared with
what went on the wire; each response fixture is served and read back. `BMDC_SAMPLES` adds the sample events
of their Scoring Program Emulator (full pairs, individual and teams events): each is decoded with unknown
properties refused and must encode back to the same data. CI does all of this. Neither the fixtures nor the
samples are copied into this repository.

The emulator itself plays the part of a scoring program, like this client, so it cannot stand in for the
Data Connector: testing against a live one needs BCS 5.

## Licence

MIT. Bridgemate is a trademark of Bridge Systems BV.
