package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/nikcorg/tldr-cli/config"
	"github.com/nikcorg/tldr-cli/storage"
)

func TestSubcommandSyntax(t *testing.T) {
	for _, input := range []string{
		"config get rotation", "config set rotation daily", "config show", "config init -f",
		"amend title News", "amend source https://example.org", "amend related https://example.org",
		"find all news", "find one -u news", "find first news",
	} {
		t.Run(input, func(t *testing.T) {
			words := strings.Fields(input)
			verb, sub, rest := words[0], words[1], words[2:]
			for _, argv := range [][]string{words, append([]string{verb + ":" + sub}, rest...)} {
				cmd, gotVerb, gotSub, args := runnableForCommand(argv[0], argv[1:])
				if !slices.Contains(cmd.Verbs(), verb) || gotVerb != verb || gotSub != sub || !slices.Equal(args, rest) {
					t.Fatalf("%q dispatched to %T as %q %q %q", argv, cmd, gotVerb, gotSub, args)
				}
				cmd.Init()
				if err := cmd.ParseArgs(gotSub, args...); err != nil {
					t.Fatalf("%q: %v", argv, err)
				}
			}
		})
	}
}

func TestOrdinaryArguments(t *testing.T) {
	for _, input := range []string{
		"find one", "find first", "find all", "find -u first", "edit title",
		"add https://example.org", "add -x https://example.org", "show -n 2",
		"help config get", "config unknown", "config", "amend", "version",
	} {
		t.Run(input, func(t *testing.T) {
			words := strings.Fields(input)
			cmd, verb, sub, args := runnableForCommand(words[0], words[1:])
			if !slices.Contains(cmd.Verbs(), words[0]) || verb != words[0] || sub != "" || !slices.Equal(args, words[1:]) {
				t.Fatalf("dispatched to %T as %q %q %q", cmd, verb, sub, args)
			}
		})
	}

	const url = "https://example.org:8080/one"
	cmd, _, sub, args := runnableForCommand(url, []string{"-i"})
	if cmd != cmdAdd || sub != "" || !slices.Equal(args, []string{url, "-i"}) {
		t.Fatalf("URL dispatched to %T as %q %q", cmd, sub, args)
	}
}

func TestMissingSubcommandArguments(t *testing.T) {
	for _, input := range []string{"config:get", "config:set rotation", "amend:title", "amend:source", "amend:related"} {
		t.Run(input, func(t *testing.T) {
			words := strings.Fields(input)
			cmd, _, sub, args := runnableForCommand(words[0], words[1:])
			cmd.Init()
			if err := cmd.ParseArgs(sub, args...); err == nil {
				t.Fatal("expected a missing argument error")
			}
		})
	}
}

func TestAmendTitle(t *testing.T) {
	cfg := config.NewWithDefaults()
	cfg.Storage.Path = t.TempDir()
	prev := stor
	stor = storage.New(cfg)
	t.Cleanup(func() { stor = prev })

	const title = "A title: with spaces"
	cmd := &addCmd{}
	cmd.Init()
	if err := cmd.ParseArgs("title", title); err != nil {
		t.Fatal(err)
	}
	if err := stor.Save(&storage.Source{Records: []*storage.Record{
		{Entries: []storage.Entry{{Title: "old"}}},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Execute("title", title); err != nil {
		t.Fatal(err)
	}
	got, err := stor.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.FirstRecord().MostRecentEntry().Title != title {
		t.Fatal("amended title was lost")
	}
	if err := stor.Save(&storage.Source{}); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Execute("title", title); !errors.Is(err, errNoEntryFound) {
		t.Fatalf("expected a missing entry error, got %v", err)
	}
}
