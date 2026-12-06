package main

import (
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func TestGitHubClient_IsImageAlreadyMirrored(t *testing.T) {
	if testing.Short() {
		t.Skip("requires GHCR package access")
	}
	godotenv.Load()
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		t.Skip("GITHUB_TOKEN with package access is required")
	}
	cfg := GithubClientConfig{
		Token:         token,
		Org:           "1mgr",
		Timeout:       30 * time.Second,
		CheckInterval: 1 * time.Second,
	}
	type args struct {
		image string
	}
	tests := []struct {
		name                   string
		args                   args
		mirrored               bool
		sinceLastMirrorChecker func(time.Duration) bool
	}{
		{
			name:                   "postgres 16",
			args:                   args{image: "postgres:16"},
			mirrored:               true,
			sinceLastMirrorChecker: func(d time.Duration) bool { return true },
		},
		{
			name:                   "postgres 11",
			args:                   args{image: "postgres:11"},
			mirrored:               true,
			sinceLastMirrorChecker: func(d time.Duration) bool { return d > time.Hour*24 },
		},
		{
			name:                   "grafana/grafana-oss",
			args:                   args{image: "grafana/grafana-oss:latest"},
			mirrored:               true,
			sinceLastMirrorChecker: func(d time.Duration) bool { return true },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &GitHubClient{
				Config: cfg,
			}
			got, got1 := g.IsImageAlreadyMirrored(tt.args.image)
			if got != tt.mirrored {
				t.Errorf("GitHubClient.IsImageAlreadyMirrored() got = %v, want %v", got, tt.mirrored)
			}
			if !tt.sinceLastMirrorChecker(got1) {
				t.Errorf("GitHubClient.IsImageAlreadyMirrored() got1 = %v", got1)
			}
		})
	}
}
