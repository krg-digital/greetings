package flags

import (
	"reflect"
	"testing"
)

func TestStringSlice(t *testing.T) {
	tests := []struct {
		name       string
		inputs     []string
		wantSlice  StringSlice
		wantString string
	}{
		{
			name:       "single value",
			inputs:     []string{"Alice"},
			wantSlice:  StringSlice{"Alice"},
			wantString: "Alice",
		},
		{
			name:       "comma-delimited with extra spaces",
			inputs:     []string{" Alice , Bob ,  Charlie "},
			wantSlice:  StringSlice{"Alice", "Bob", "Charlie"},
			wantString: "Alice,Bob,Charlie",
		},
		{
			name:       "multiple flag invocations",
			inputs:     []string{"Alice,Bob", "Charlie"},
			wantSlice:  StringSlice{"Alice", "Bob", "Charlie"},
			wantString: "Alice,Bob,Charlie",
		},
		{
			name:       "ignores empty segments",
			inputs:     []string{"Alice,, ,Bob,"},
			wantSlice:  StringSlice{"Alice", "Bob"},
			wantString: "Alice,Bob",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got StringSlice
			for _, in := range tt.inputs {
				if err := got.Set(in); err != nil {
					t.Fatalf("Set(%q) returned unexpected error: %v", in, err)
				}
			}
			if !reflect.DeepEqual(got, tt.wantSlice) {
				t.Errorf("slice = %#v, want %#v", got, tt.wantSlice)
			}
			if got.String() != tt.wantString {
				t.Errorf("String() = %q, want %q", got.String(), tt.wantString)
			}
		})
	}
}
