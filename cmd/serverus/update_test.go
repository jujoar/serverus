package main

import (
	"flag"
	"slices"
	"testing"
)

func TestRestartArgs(t *testing.T) {
	set := flag.NewFlagSet("serverus", flag.ContinueOnError)
	var launch launchFlags
	launch.register(set)
	set.String("config", "config.json", "")
	set.String("user", "", "")
	set.Bool("after-update", false, "")
	if err := set.Parse([]string{"--kiosk", "--no-browser", `-config=C:\My Games\config.json`, "-user=x", "-after-update"}); err != nil {
		t.Fatal(err)
	}
	got := restartArgs(set)
	want := []string{`-config=C:\My Games\config.json`, "-kiosk=true", "-no-browser=true"}
	if !slices.Equal(got, want) {
		t.Errorf("args = %q", got)
	}
	// What is passed on reads back as the same flags.
	again := flag.NewFlagSet("serverus", flag.ContinueOnError)
	var relaunched launchFlags
	relaunched.register(again)
	config := again.String("config", "config.json", "")
	if err := again.Parse(got); err != nil || relaunched != launch || *config != `C:\My Games\config.json` {
		t.Errorf("parsed %+v %q, %v", relaunched, *config, err)
	}
}
