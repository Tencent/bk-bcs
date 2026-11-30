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

package common

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Tencent/bk-bcs/bcs-common/common/kms"

	"github.com/Tencent/bk-bcs/bcs-services/bcs-bkcmdb-synchronizer/internal/pkg/option"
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

func newKMSTestOption() *option.BkcmdbSynchronizerOption {
	opt := &option.BkcmdbSynchronizerOption{}
	opt.CMDB.AppSecret = "origin"
	opt.BkUser.AppSecret = "origin"
	return opt
}

func TestInitFromKMS_Disabled(t *testing.T) {
	t.Setenv(kms.EnvEnable, "")
	opt := newKMSTestOption()
	if err := InitFromKMS(opt); err != nil {
		t.Fatal(err)
	}
	if opt.CMDB.AppSecret != "origin" || opt.BkUser.AppSecret != "origin" {
		t.Fatalf("disabled KMS must be a no-op: %+v %+v", opt.CMDB, opt.BkUser)
	}
}

func TestInitFromKMS_Override(t *testing.T) {
	for _, tc := range []kmsCase{
		{"cmdb_synchronizer", bkAppPlaintext("cmdb_synchronizer", "s1", "default", "s2"), "s1"},
		{"no fallback to default", bkAppPlaintext("default", "s2"), "origin"},
		{"secret empty keeps origin", bkAppPlaintext("cmdb_synchronizer", ""), "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			opt := newKMSTestOption()
			if err := InitFromKMS(opt); err != nil {
				t.Fatal(err)
			}
			// cmdb 与 bkUser 共用同一个实例
			if opt.CMDB.AppSecret != tc.want || opt.BkUser.AppSecret != tc.want {
				t.Fatalf("cmdb=%q bkUser=%q, want %q", opt.CMDB.AppSecret, opt.BkUser.AppSecret, tc.want)
			}
		})
	}
}

func TestInitFromKMS_DecryptFailed(t *testing.T) {
	enableKMSForTest(t, "", errors.New("bad key"))
	if err := InitFromKMS(newKMSTestOption()); err == nil {
		t.Fatal("want error")
	}
}

func TestInitFromKMS_RabbitMQ(t *testing.T) {
	cases := []struct {
		name, plaintext, wantUser, wantPwd string
	}{
		{"both", `{"rabbitmq":{"cmdb_synchronizer":{"username":"u","password":"p"}}}`, "u", "p"},
		{"password only", `{"rabbitmq":{"cmdb_synchronizer":{"password":"p"}}}`, "origin-user", "p"},
		{"no fallback to default", `{"rabbitmq":{"default":{"password":"p"}}}`, "origin-user", "origin"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			opt := newKMSTestOption()
			opt.RabbitMQ.Username = "origin-user"
			opt.RabbitMQ.Password = "origin"
			if err := InitFromKMS(opt); err != nil {
				t.Fatal(err)
			}
			if opt.RabbitMQ.Username != tc.wantUser || opt.RabbitMQ.Password != tc.wantPwd {
				t.Fatalf("got %q/%q, want %q/%q", opt.RabbitMQ.Username, opt.RabbitMQ.Password, tc.wantUser, tc.wantPwd)
			}
		})
	}
}

func TestInitFromKMS_BCSToken(t *testing.T) {
	for _, tc := range []struct {
		name, plaintext, wantBearer, wantProjUser, wantProjToken string
	}{
		{"all", `{"bcs":{"cmdb_synchronizer":{"token":"b"},"cmdb_project":{"username":"pu","token":"pt"},` +
			`"gateway":{"token":"g"}}}`, "b", "pu", "pt"},
		{"bearer fallback to gateway", `{"bcs":{"gateway":{"token":"g"}}}`, "g", "origin-user", "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			opt := newKMSTestOption()
			opt.Bcsapi.BearerToken, opt.Bcsapi.ProjectUsername, opt.Bcsapi.ProjectToken = "origin", "origin-user", "origin"
			if err := InitFromKMS(opt); err != nil {
				t.Fatal(err)
			}
			if opt.Bcsapi.BearerToken != tc.wantBearer || opt.Bcsapi.ProjectUsername != tc.wantProjUser ||
				opt.Bcsapi.ProjectToken != tc.wantProjToken {
				t.Fatalf("got %+v", opt.Bcsapi)
			}
		})
	}
}
