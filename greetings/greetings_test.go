package greetings

import (
	"strings"
	"testing"
)

func TestHello(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "standard name", input: "Gladys", wantErr: false},
		{name: "name with spaces", input: "Ada Lovelace", wantErr: false},
		{name: "empty string", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := Hello(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Hello(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && !strings.Contains(msg, tt.input) {
				t.Errorf("Hello(%q) = %q, want substring %q", tt.input, msg, tt.input)
			}
		})
	}
}

func TestHellos(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		wantLen int
		wantErr bool
	}{
		{
			name:    "multiple valid names",
			input:   []string{"Gladys", "Samantha", "Darrin"},
			wantLen: 3,
			wantErr: false,
		},
		{
			name:    "empty slice",
			input:   []string{},
			wantLen: 0,
			wantErr: false,
		},
		{
			name:    "contains empty name",
			input:   []string{"Gladys", ""},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msgs, err := Hellos(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Hellos(%v) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if len(msgs) != tt.wantLen {
				t.Fatalf("len(Hellos(%v)) = %d, want %d", tt.input, len(msgs), tt.wantLen)
			}
			for _, person := range tt.input {
				msg, ok := msgs[person]
				if !ok {
					t.Errorf("missing greeting for %q", person)
				}
				if !strings.Contains(msg, person) {
					t.Errorf("greeting %q does not contain %q", msg, person)
				}
			}
		})
	}
}
