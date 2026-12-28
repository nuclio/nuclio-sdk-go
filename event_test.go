/*
Copyright 2026 The Nuclio Authors.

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

package nuclio

import "testing"

type authInfoEvent struct {
	AbstractEvent
	authInfo *AuthInfo
}

func (e *authInfoEvent) GetAuthInfo() *AuthInfo {
	return e.authInfo
}

func TestAbstractEventAuthInfoDefaultsToNil(t *testing.T) {
	var event Event = &AbstractEvent{}
	if event.GetAuthInfo() != nil {
		t.Fatal("expected nil AuthInfo by default")
	}

	event = &MemoryEvent{}
	if event.GetAuthInfo() != nil {
		t.Fatal("expected nil AuthInfo on MemoryEvent")
	}
}

func TestEventAuthInfoCanBeOverridden(t *testing.T) {
	var event Event = &authInfoEvent{authInfo: &AuthInfo{Issuer: "issuer-a", Identity: "alice"}}
	authInfo := event.GetAuthInfo()
	if authInfo == nil || authInfo.Issuer != "issuer-a" || authInfo.Identity != "alice" {
		t.Fatalf("unexpected AuthInfo: %+v", authInfo)
	}
}
