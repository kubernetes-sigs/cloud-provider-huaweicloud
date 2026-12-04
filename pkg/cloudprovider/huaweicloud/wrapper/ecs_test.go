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

package wrapper

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	ecs "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"sigs.k8s.io/cloud-provider-huaweicloud/pkg/config"
)

// withFakeEcsServer points the ECS SDK client at a local fake server that always
// answers ShowServer with body.
func withFakeEcsServer(t *testing.T, expectedID, body string) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/cloudservers/"+expectedID) {
			t.Errorf("unexpected request path %q, want it to contain %q", r.URL.Path, "/cloudservers/"+expectedID)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)

	original := newEcsClient
	newEcsClient = func(*config.AuthOptions) *ecs.EcsClient {
		hc := core.NewHcHttpClientBuilder().
			WithEndpoint(server.URL).
			WithCredential(basic.NewCredentialsBuilder().
				WithAk("ak").
				WithSk("sk").
				WithProjectId("project-id").
				Build()).
			Build()
		return ecs.NewEcsClient(hc)
	}
	t.Cleanup(func() { newEcsClient = original })
}

func TestEcsClientGet(t *testing.T) {
	tests := []struct {
		name       string
		instanceID string
		body       string
		wantID     string
		wantCode   codes.Code
		wantErr    string
	}{
		{
			name:       "returns the instance detail",
			instanceID: "i-1",
			body:       `{"server": {"id": "i-1", "status": "ACTIVE"}}`,
			wantID:     "i-1",
		},
		{
			name:       "treats a DELETED instance as not found",
			instanceID: "i-2",
			body:       `{"server": {"id": "i-2", "status": "DELETED"}}`,
			wantCode:   codes.NotFound,
			wantErr:    "has been deleted",
		},
		{
			name:       "rejects an empty instance detail",
			instanceID: "i-3",
			body:       `{"server": null}`,
			wantErr:    "empty ecs detail",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withFakeEcsServer(t, tt.instanceID, tt.body)

			client := &EcsClient{}
			instance, err := client.Get(tt.instanceID)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Get(%q) returned unexpected error: %v", tt.instanceID, err)
				}
				if instance.Id != tt.wantID {
					t.Errorf("Get(%q) = %q, want %q", tt.instanceID, instance.Id, tt.wantID)
				}
				return
			}

			if err == nil {
				t.Fatalf("Get(%q) returned no error, want one containing %q", tt.instanceID, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Get(%q) error = %v, want it to contain %q", tt.instanceID, err, tt.wantErr)
			}
			if tt.wantCode != 0 && status.Code(err) != tt.wantCode {
				t.Errorf("Get(%q) error code = %v, want %v", tt.instanceID, status.Code(err), tt.wantCode)
			}
		})
	}
}
