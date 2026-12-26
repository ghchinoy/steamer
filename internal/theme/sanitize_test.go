// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package theme

import "testing"

func TestSanitize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain_utf8",
			input: "example.com — ACTIVE",
			want:  "example.com — ACTIVE",
		},
		{
			name:  "csi_color_and_clear",
			input: "\x1b[31mFAKE\x1b[0m\x1b[2J",
			want:  "FAKE",
		},
		{
			name:  "osc52_clipboard_and_osc8_hyperlink",
			input: "\x1b]52;c;cHdu\x07\x1b]8;;https://evil.example\x1b\\click\x1b]8;;\x1b\\",
			want:  "click",
		},
		{
			name:  "newlines_cr_and_c0_c1_controls",
			input: "line1\r\nline2\tcol\x00\x07\x7f\u009b31m",
			want:  "line1  line2 col31m",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Sanitize(tc.input); got != tc.want {
				t.Errorf("Sanitize(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
