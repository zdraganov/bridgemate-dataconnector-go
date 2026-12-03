// Command bmdc talks to a Bridgemate Data Connector from the command line, to
// check a venue setup: is the Data Connector reachable, what is BCS running,
// what has come in from the Bridgemates.
//
//	bmdc [-url http://192.168.1.50:5079] [-club ID] [-key KEY] <command> [args]
//
// Commands:
//
//	version                 the Data Connector's version (GET /)
//	ping [text]             send a Ping and print the echo
//	running                 the event and sessions BCS runs, and the file locations
//	sessions                all sessions in BCS's scoring file
//	movements <session>     the movements of all sections of a session
//	results <session>       all results of a session (does not accept them)
//	players <session>       all player data of a session
//	seats <session>         all participations of a session
//	deals <session>         all hand records of a session
//	tdcalls <session>       all TD calls of a session
//
// The club id and licence key can also be given as BMDC_CLUB and BMDC_KEY,
// the address as BMDC_URL. Output is JSON.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	dc "github.com/zdraganov/bridgemate-dataconnector-go"
)

func main() {
	url := flag.String("url", env("BMDC_URL", dc.DefaultBaseURL), "address of the Data Connector")
	club := flag.String("club", os.Getenv("BMDC_CLUB"), "club id")
	key := flag.String("key", os.Getenv("BMDC_KEY"), "licence key of the club")
	timeout := flag.Duration("timeout", 30*time.Second, "timeout of a request")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: bmdc [flags] version|ping|running|sessions|movements|results|players|seats|deals|tdcalls [session]")
		flag.PrintDefaults()
	}
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		os.Exit(2)
	}
	c := dc.New(*url, *club, *key)
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	session := func() string {
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "bmdc %s: a session guid is needed (see bmdc running)\n", args[0])
			os.Exit(2)
		}
		return args[1]
	}
	var out any
	var err error
	switch args[0] {
	case "version":
		out, err = c.Version(ctx)
	case "ping":
		text := "bmdc " + time.Now().Format(time.RFC3339)
		if len(args) > 1 {
			text = args[1]
		}
		out, err = c.Ping(ctx, text)
	case "running":
		out, err = c.ManageBCS(ctx, dc.ManageGetRunningSessions|dc.ManageGetScoringFileLocation|dc.ManageGetDataConnectorFileLocation)
	case "sessions":
		out, err = c.ManageBCS(ctx, dc.ManageGetAllSessionsInformation)
	case "movements":
		out, err = c.GetAllMovements(ctx, session())
	case "results":
		out, err = c.PollAllResults(ctx, session())
	case "players":
		out, err = c.PollAllPlayerData(ctx, session())
	case "seats":
		out, err = c.PollAllParticipations(ctx, session())
	case "deals":
		out, err = c.PollAllHandrecords(ctx, session())
	case "tdcalls":
		out, err = c.PollAllTdCalls(ctx, session())
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "bmdc:", err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(out)
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}
