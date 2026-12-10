/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package huaweicloud

import "testing"

func TestParseInstanceID(t *testing.T) {
	tests := []struct {
		name       string
		providerID string
		wantID     string
		wantErr    bool
	}{
		{
			name:       "standard provider ID",
			providerID: "huaweicloud:///i-123",
			wantID:     "i-123",
		},
		{
			name:       "provider ID with a single slash",
			providerID: "huaweicloud://i-123",
			wantID:     "i-123",
		},
		{
			name:       "bare instance ID",
			providerID: "i-123",
			wantID:     "i-123",
		},
		{
			name:       "empty provider ID",
			providerID: "",
			wantErr:    true,
		},
		{
			name:       "provider ID of another cloud",
			providerID: "aws:///i-123",
			wantErr:    true,
		},
		{
			name:       "provider ID without instance ID",
			providerID: "huaweicloud://",
			wantErr:    true,
		},
		{
			name:       "provider ID with empty instance ID",
			providerID: "huaweicloud:///",
			wantErr:    true,
		},
		{
			name:       "provider ID with a nested path",
			providerID: "huaweicloud:///i-123/subnet",
			wantErr:    true,
		},
		{
			name:       "provider ID with a trailing slash",
			providerID: "huaweicloud:///i-123/",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, err := parseInstanceID(tt.providerID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseInstanceID(%q) error = %v, wantErr %v", tt.providerID, err, tt.wantErr)
			}
			if gotID != tt.wantID {
				t.Errorf("parseInstanceID(%q) = %q, want %q", tt.providerID, gotID, tt.wantID)
			}
		})
	}
}
