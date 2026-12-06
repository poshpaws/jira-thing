package main

import (
	"context"
	"fmt"
	"slices"

	"jira-thing/internal/auth"
	vercheck "jira-thing/internal/version"
)

// command is one top-level CLI command: its names (primary first, then
// aliases) and the function that runs it with the remaining arguments.
type command struct {
	names []string
	run   func(args []string)
}

// commandTable lists every top-level command. parity_test.go reads the
// primary names from here to check each command has an MCP tool. It is a
// function rather than a var so run funcs may refer back to it without an
// initialisation cycle.
func commandTable() []command {
	return []command{
		{[]string{"version", "--version", "-v"}, func([]string) {
			fmt.Println("jira-thing " + version)
		}},
		{[]string{"check-update", "cu"}, func([]string) {
			fmt.Println(vercheck.CheckMessage(version))
		}},
		{[]string{"self-update", "su"}, noArgs(runSelfUpdate)},
		{[]string{"help", "--help", "-h"}, noArgs(printUsage)},
		{[]string{"template", "te"}, runTemplate},
		{[]string{"create", "cr"}, runCreate},
		{[]string{"my-tasks", "mt"}, runMyTasks},
		{[]string{"list", "ls"}, runList},
		{[]string{"state", "sta"}, runState},
		{[]string{"assign", "as"}, runAssign},
		{[]string{"transition", "tr"}, runTransition},
		{[]string{"menu", "m"}, noArgs(runMenu)},
		{[]string{"epic"}, runEpic},
		{[]string{"sprint", "sp"}, runSprint},
		{[]string{"worklog", "wl"}, runWorklog},
		{[]string{"delete"}, runDelete},
		{[]string{"clone"}, runClone},
		{[]string{"me"}, runMe},
		{[]string{"watch"}, runWatch},
		{[]string{"unwatch"}, runUnwatch},
		{[]string{"watchers"}, runWatchers},
		{[]string{"board"}, runBoard},
		{[]string{"project"}, runProject},
		{[]string{"release"}, runRelease},
		{[]string{"open", "o"}, runOpen},
		{[]string{"update", "up"}, runUpdate},
		{[]string{"edit", "ed"}, runEdit},
		{[]string{"last-comment", "lc"}, runLastComment},
		{[]string{"attach", "at"}, runAttach},
		{[]string{"describe", "de"}, runDescribe},
		{[]string{"link-types", "lt"}, runLinkTypes},
		{[]string{"link", "ln"}, runLink},
		{[]string{"unlink", "ul"}, runUnlink},
		{[]string{"remote-link", "rl"}, runRemoteLink},
		{[]string{"clear-auth"}, func([]string) {
			if err := auth.ClearCredentials(); err != nil {
				fatal("clearing credentials: %v", err)
			}
		}},
		{[]string{"point-check", "pc"}, noArgs(runPointCheck)},
		{[]string{"toil-check", "toil", "tc"}, noArgs(runToilCheck)},
		{[]string{"toil-sync", "ts"}, noArgs(runToilSync)},
		{[]string{"conf"}, runConf},
		{[]string{"subtask", "st"}, runSubtask},
		{[]string{"serve-mcp"}, noArgs(runServeMCP)},
		{[]string{"diagnose", "diag"}, runDiagnose},
		{[]string{"completion"}, runCompletion},
	}
}

// noArgs adapts a command that takes no arguments to the command signature.
func noArgs(fn func()) func([]string) {
	return func([]string) { fn() }
}

// lookupCommand returns the run func for name, matching primary names and aliases.
func lookupCommand(name string) (func([]string), bool) {
	for _, c := range commandTable() {
		if slices.Contains(c.names, name) {
			return c.run, true
		}
	}
	return nil, false
}

// cliContext is the context for API calls and subprocesses started by CLI
// commands. Commands run to completion or exit, so nothing cancels it yet;
// this is the one place to add signal-driven cancellation.
func cliContext() context.Context {
	return context.Background()
}
