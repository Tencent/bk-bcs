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

package apiserver

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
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

func TestResolveQueueAddress(t *testing.T) {
	const origin = "amqp://bcs:origin@mq:5672"
	cases := []struct {
		name, plaintext, want string
	}{
		{"uri replaces whole", `{"rabbitmq":{"storage":{"password":"p","uri":"amqp://u:p@w@other:5672"}}}`,
			"amqp://u:p@w@other:5672"},
		{"password", `{"rabbitmq":{"storage":{"password":"kms-pwd"}}}`, "amqp://bcs:kms-pwd@mq:5672"},
		{"instance missing keeps origin", `{"rabbitmq":{"default":{"password":"p"}}}`, origin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			got, err := resolveQueueAddress(origin)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("disabled keeps original logic", func(t *testing.T) {
		t.Setenv(kms.EnvEnable, "")
		want, wantErr := transQueueAddressPwd(origin)
		got, err := resolveQueueAddress(origin)
		if got != want || (err == nil) != (wantErr == nil) {
			t.Fatalf("got %q/%v, want %q/%v", got, err, want, wantErr)
		}
	})
	t.Run("decrypt failed", func(t *testing.T) {
		enableKMSForTest(t, "", errors.New("bad key"))
		if _, err := resolveQueueAddress(origin); err == nil {
			t.Fatal("want error")
		}
	})
}

func TestReplaceAMQPUserinfo(t *testing.T) {
	cases := []struct {
		name, address, username, password string
		wantUser, wantPwd, wantHost       string
	}{
		{"password only", "amqp://bcs:old@mq:5672/vhost", "", "new", "bcs", "new", "mq:5672"},
		{"both", "amqp://bcs:old@mq:5672", "u", "p", "u", "p", "mq:5672"},
		{"special chars escaped", "amqp://bcs:old@mq:5672", "", "p@ss:/w?#", "bcs", "p@ss:/w?#", "mq:5672"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := replaceAMQPUserinfo(tc.address, tc.username, tc.password)
			if err != nil {
				t.Fatal(err)
			}
			u, err := url.Parse(got)
			if err != nil {
				t.Fatalf("result %q is not a valid url: %v", got, err)
			}
			pwd, _ := u.User.Password()
			if u.User.Username() != tc.wantUser || pwd != tc.wantPwd || u.Host != tc.wantHost {
				t.Fatalf("got %q, want user=%q pwd=%q host=%q", got, tc.wantUser, tc.wantPwd, tc.wantHost)
			}
		})
	}

	// 未替换的部分原样保留（chart 拼出的地址不转义，密码中可能含 @）
	got, err := replaceAMQPUserinfo("amqp://bcs:a@b@mq:5672", "u", "")
	if err != nil || got != "amqp://u:a@b@mq:5672" {
		t.Fatalf("got %q, err %v", got, err)
	}

	// 地址不合法时报错，且不带出地址内容
	for _, bad := range []string{"mq:5672", "amqp://secret-host:5672"} {
		_, err := replaceAMQPUserinfo(bad, "u", "p")
		if err == nil || strings.Contains(err.Error(), "secret-host") {
			t.Fatalf("address %q: want error without address content, got %v", bad, err)
		}
	}
}

func TestOverrideMongoFromKMS_Storage(t *testing.T) {
	const plaintext = `{"mongodb":{"storage":{"username":"s","password":"sp"},"storage_event":{"password":"ep"}}}`
	cases := []struct {
		key, plaintext, wantUser, wantPwd string
	}{
		{"mongodb/dynamic", plaintext, "s", "sp"},
		{"mongodb/clusterConfig", plaintext, "s", "sp"},
		{"mongodb/event", plaintext, "origin-user", "ep"},
		{"mongodb/event", `{"mongodb":{"storage":{"username":"s","password":"sp"}}}`, "s", "sp"},
		{"mongodb/dynamic", `{"mongodb":{"default":{"password":"d"}}}`, "origin-user", "origin"},
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			user, pwd := "origin-user", "origin"
			if err := overrideMongoFromKMS(kmsMongoInstances(tc.key), &user, &pwd); err != nil {
				t.Fatal(err)
			}
			if user != tc.wantUser || pwd != tc.wantPwd {
				t.Fatalf("got %q/%q, want %q/%q", user, pwd, tc.wantUser, tc.wantPwd)
			}
		})
	}
}
