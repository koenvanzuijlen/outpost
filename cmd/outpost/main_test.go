package main

import "testing"

// TestEnvBool checks that envBool parses boolean values, uses the default for an unset variable,
// and rejects values that strconv.ParseBool does not accept.
func TestEnvBool(t *testing.T) {
	tests := []struct {
		name    string
		value   *string
		want    bool
		wantErr bool
	}{
		{name: "unset", value: nil, want: false, wantErr: false},
		{name: "true", value: ptr("true"), want: true, wantErr: false},
		{name: "one", value: ptr("1"), want: true, wantErr: false},
		{name: "false", value: ptr("false"), want: false, wantErr: false},
		{name: "yes", value: ptr("yes"), want: false, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value != nil {
				t.Setenv("OUTPOST_TEST_BOOL", *tt.value)
			}

			got, err := envBool("OUTPOST_TEST_BOOL", false)
			if (err != nil) != tt.wantErr {
				t.Fatalf("envBool() error = %v, want error %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("envBool() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestParseRefreshSchedule checks which values parseRefreshSchedule accepts as the schedule of the IGDB refresh.
func TestParseRefreshSchedule(t *testing.T) {
	tests := []struct {
		value        string
		wantSchedule string
		wantEnabled  bool
		wantErr      bool
	}{
		{"0 4 * * *", "0 4 * * *", true, false},
		{"30 3 * * 1", "30 3 * * 1", true, false},
		{"@daily", "@daily", true, false},
		{" 0 4 * * * ", "0 4 * * *", true, false},
		{"off", "", false, false},
		{"", "", false, true},
		{"61 4 * * *", "", false, true},
		{"every day", "", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			schedule, enabled, err := parseRefreshSchedule(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseRefreshSchedule(%q) error = %v, want error %v", tt.value, err, tt.wantErr)
			}
			if schedule != tt.wantSchedule {
				t.Errorf("parseRefreshSchedule(%q) schedule = %q, want %q", tt.value, schedule, tt.wantSchedule)
			}
			if enabled != tt.wantEnabled {
				t.Errorf("parseRefreshSchedule(%q) enabled = %v, want %v", tt.value, enabled, tt.wantEnabled)
			}
		})
	}
}

// ptr returns a pointer to s.
func ptr(s string) *string { return &s }
