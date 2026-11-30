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

package config

import (
	"encoding/json"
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

// bkAppPlaintext 生成只含 bkapp_id_secret 的明文，参数为 实例名, app_secret 交替排列
func bkAppPlaintext(kv ...string) string {
	instances := map[string]map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		instances[kv[i]] = map[string]string{"app_code": "bk_bcs", "app_secret": kv[i+1]}
	}
	b, _ := json.Marshal(map[string]any{"bkapp_id_secret": instances})
	return string(b)
}

// kmsCase 单个覆盖用例：plaintext 为 KMS 明文，want 为期望的 app_secret
type kmsCase struct {
	name      string
	plaintext string
	want      string
}

func newKMSTestTarget() *Configurations {
	c := &Configurations{Base: &BaseConf{}, Redis: &RedisConf{}, Repository: &RepositoryConf{}, BCS: &BCSConf{}}
	c.Base.AppSecret = "origin"
	return c
}

func TestInitFromKMS_Disabled(t *testing.T) {
	t.Setenv(kms.EnvEnable, "")
	c := newKMSTestTarget()
	if err := c.initFromKMS(); err != nil {
		t.Fatal(err)
	}
	if c.Base.AppSecret != "origin" {
		t.Fatalf("got %q, want origin", c.Base.AppSecret)
	}
}

func TestInitFromKMS_Override(t *testing.T) {
	for _, tc := range []kmsCase{
		{"webconsole first", bkAppPlaintext("webconsole", "s1", "default", "s2"), "s1"},
		{"fallback to default", bkAppPlaintext("webconsole", "", "default", "s2"), "s2"},
		{"instance missing keeps origin", bkAppPlaintext("other", "s3"), "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			c := newKMSTestTarget()
			if err := c.initFromKMS(); err != nil {
				t.Fatal(err)
			}
			if c.Base.AppSecret != tc.want {
				t.Fatalf("got %q, want %q", c.Base.AppSecret, tc.want)
			}
		})
	}
}

func TestInitFromKMS_DecryptFailed(t *testing.T) {
	enableKMSForTest(t, "", errors.New("bad key"))
	c := newKMSTestTarget()
	if err := c.initFromKMS(); err == nil {
		t.Fatal("want error")
	}
	if c.Base.AppSecret != "origin" {
		t.Fatalf("secret changed on error: %q", c.Base.AppSecret)
	}
}

func TestInitFromKMS_Redis(t *testing.T) {
	for _, tc := range []kmsCase{
		{"webconsole first", `{"redis":{"webconsole":{"password":"r1"},"webconsole_storage":{"password":"r2"}}}`, "r1"},
		{"fallback to webconsole_storage", `{"redis":{"webconsole":{"password":""},"webconsole_storage":{"password":"r2"}}}`, "r2"},
		{"no fallback to default", `{"redis":{"default":{"password":"d"}}}`, "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			c := newKMSTestTarget()
			c.Redis.Password = "origin"
			if err := c.initFromKMS(); err != nil {
				t.Fatal(err)
			}
			if c.Redis.Password != tc.want {
				t.Fatalf("got %q, want %q", c.Redis.Password, tc.want)
			}
			// app_secret 未配置时保持原值
			if got := c.Base.AppSecret; got != "origin" {
				t.Fatalf("app_secret changed: %q", got)
			}
		})
	}
}

func TestInitFromKMS_BKRepo(t *testing.T) {
	for _, tc := range []struct {
		name, plaintext, wantUser, wantPwd string
		wantEncrypted                      bool
	}{
		{"both", `{"bkrepo":{"webconsole":{"username":"u","password":"p"}}}`, "u", "p", false},
		{"password only", `{"bkrepo":{"webconsole":{"password":"p"}}}`, "origin-user", "p", false},
		{"username only keeps encrypted", `{"bkrepo":{"webconsole":{"username":"u"}}}`, "u", "origin", true},
		{"instance missing", `{"bkrepo":{"other":{"password":"x"}}}`, "origin-user", "origin", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			c := newKMSTestTarget()
			c.Repository.Bkrepo.Username, c.Repository.Bkrepo.Password = "origin-user", "origin"
			if err := c.initFromKMS(); err != nil {
				t.Fatal(err)
			}
			if c.Repository.Bkrepo.Username != tc.wantUser || c.Repository.Bkrepo.Password != tc.wantPwd {
				t.Fatalf("got %q/%q, want %q/%q", c.Repository.Bkrepo.Username, c.Repository.Bkrepo.Password,
					tc.wantUser, tc.wantPwd)
			}
		})
	}
}

func TestInitFromKMS_BCSToken(t *testing.T) {
	for _, tc := range []kmsCase{
		{"webconsole first", `{"bcs":{"webconsole":{"token":"t1"},"gateway":{"token":"g"}}}`, "t1"},
		{"fallback to gateway", `{"bcs":{"gateway":{"token":"g"}}}`, "g"},
		{"none keeps origin", `{"bcs":{"other":{"token":"x"}}}`, "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			c := newKMSTestTarget()
			c.BCS.Token = "origin"
			if err := c.initFromKMS(); err != nil {
				t.Fatal(err)
			}
			if c.BCS.Token != tc.want {
				t.Fatalf("got %q, want %q", c.BCS.Token, tc.want)
			}
		})
	}
}
