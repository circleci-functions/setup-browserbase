package main

import (
	"context"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk/sdktest"
)

func TestSetOutputs(t *testing.T) {
	cases := []struct {
		name   string
		failed []string
		want   map[string]any
	}{
		{
			name:   "some paths failed",
			failed: []string{"/pricing", "/login"},
			want:   map[string]any{"failed-paths": []string{"/pricing", "/login"}, "replay-url": "https://browserbase.com/sessions/abc"},
		},
		{
			name: "all paths passed",
			want: map[string]any{"failed-paths": []string{}, "replay-url": "https://browserbase.com/sessions/abc"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)
			assert.NilError(t, setOutputs(context.Background(), srv.Client(), tc.failed, "https://browserbase.com/sessions/abc"))
			assert.Check(t, cmp.DeepEqual(srv.Outputs(), tc.want))
		})
	}
}

func TestSetReplayURLs(t *testing.T) {
	cases := []struct {
		name string
		urls []string
		want []string
	}{
		{
			name: "one per session",
			urls: []string{"https://browserbase.com/sessions/a", "https://browserbase.com/sessions/b"},
			want: []string{"https://browserbase.com/sessions/a", "https://browserbase.com/sessions/b"},
		},
		{
			name: "no sessions opened",
			want: []string{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)
			assert.NilError(t, setReplayURLs(context.Background(), srv.Client(), tc.urls))
			assert.Check(t, cmp.DeepEqual(srv.Outputs(), map[string]any{"replay-urls": tc.want}))
		})
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-browserbase", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
