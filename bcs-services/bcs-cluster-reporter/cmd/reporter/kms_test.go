/*
 * Tencent is pleased to support the open source community by making Blueking Container Service available.
 * Copyright (C) 2019 THL A29 Limited, a Tencent company. All rights reserved.
 * Licensed under the MIT License (the "License"); you may not use this file except
 * in compliance with the License. You may obtain a copy of the License at
 * http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing, software distributed under
 * the License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the specific language governing permissions and
 * limitations under the License.
 */

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Tencent/bk-bcs/bcs-common/common/kms"
)

// enableKMSForTest 启用 KMS 并让解密返回 plaintext / err
func enableKMSForTest(t *testing.T, plaintext string, err error) {
	t.Helper()
	envelope := filepath.Join(t.TempDir(), "envelope")
	if wErr := os.WriteFile(envelope, []byte("envelope"), 0o600); wErr != nil {
		t.Fatal(wErr)
	}
	t.Setenv(kms.EnvEnable, "true")
	t.Setenv(kms.EnvPrivateKey, "key")
	t.Setenv(kms.EnvEnvelopeFile, envelope)
	t.Cleanup(kms.SetDecryptFuncForTest(func(string, string) (string, error) { return plaintext, err }))
}

func TestOverrideReporterTokens(t *testing.T) {
	for _, tc := range []struct {
		name, plaintext, want string
	}{
		{"gateway first", `{"bcs":{"gateway":{"token":"g"},"reporter":{"token":"r"}}}`, "g"},
		{"fallback to reporter", `{"bcs":{"reporter":{"token":"r"}}}`, "r"},
		{"none", `{"bcs":{"other":{"token":"x"}}}`, "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			gw, cm := "origin", "origin"
			if err := overrideBCSTokenFromKMS(kmsInstancesReporter, &gw, &cm); err != nil {
				t.Fatal(err)
			}
			if gw != tc.want || cm != tc.want {
				t.Fatalf("got %q/%q, want %q", gw, cm, tc.want)
			}
		})
	}

	t.Setenv(kms.EnvEnable, "")
	gw := "origin"
	if err := overrideBCSTokenFromKMS(kmsInstancesReporter, &gw); err != nil || gw != "origin" {
		t.Fatalf("disabled KMS must be a no-op: %q %v", gw, err)
	}
	enableKMSForTest(t, "", errors.New("bad key"))
	if err := overrideBCSTokenFromKMS(kmsInstancesReporter, &gw); err == nil {
		t.Fatal("want error")
	}
}
