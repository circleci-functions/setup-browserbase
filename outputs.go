package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
)

// outputs are the values smoke and playwright hand to later steps in the job,
// read with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "failed-paths", Type: "list", Description: "The paths that failed, an empty list when all pass."},
	{Name: "replay-url", Type: "string", Description: "The Browserbase session replay URL."},
	{Name: "replay-urls", Type: "list", Description: "The Browserbase session replay URLs, one per session the run opened, an empty list when it opened none."},
}

// setOutputs sets the outcome of a smoke run. A run outside a job is not an
// error.
func setOutputs(ctx context.Context, client *sdk.Client, failed []string, replayURL string) error {
	if failed == nil {
		failed = []string{}
	}
	if err := setOutput(ctx, client, "failed-paths", failed); err != nil {
		return err
	}
	return setOutput(ctx, client, "replay-url", replayURL)
}

// setReplayURLs sets the replay of every session a playwright run opened.
func setReplayURLs(ctx context.Context, client *sdk.Client, urls []string) error {
	if urls == nil {
		urls = []string{}
	}
	return setOutput(ctx, client, "replay-urls", urls)
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
