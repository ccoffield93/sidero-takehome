package main

import (
	"testing"
)

func TestParsePort(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    int
		wantErr bool
	}{
		{name: "default port", want: 8080},
		{name: "custom port", args: []string{"--port", "9090"}, want: 9090},
		{name: "port one", args: []string{"--port", "1"}, want: 1},
		{name: "port 65535", args: []string{"--port", "65535"}, want: 65535},
		{name: "zero port", args: []string{"--port", "0"}, wantErr: true},
		{name: "port above range", args: []string{"--port", "65536"}, wantErr: true},
		{name: "invalid port", args: []string{"--port", "abc"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePort(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parsePort(%v) returned no error", tt.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePort(%v) returned an unexpected error: %v", tt.args, err)
			}
			if got != tt.want {
				t.Errorf("parsePort(%v) = %d, want %d", tt.args, got, tt.want)
			}
		})
	}
}
