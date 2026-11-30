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
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Tencent/bk-bcs/bcs-common/common/kms"
)

const testAppYaml = `
app:
  code: bk_bcs
  secret: origin-secret
`

// writeConf 写入一份最小配置文件，返回路径
func writeConf(t *testing.T) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "conf.yaml")
	require.NoError(t, os.WriteFile(f, []byte(testAppYaml), 0o600))
	return f
}

// enableKMS 启用 KMS 并让解密返回 plaintext / err
func enableKMS(t *testing.T, plaintext string, err error) {
	t.Helper()
	envelope := filepath.Join(t.TempDir(), "envelope")
	require.NoError(t, os.WriteFile(envelope, []byte("envelope"), 0o600))
	t.Setenv(kms.EnvEnable, "true")
	t.Setenv(kms.EnvPrivateKey, "key")
	t.Setenv(kms.EnvEnvelopeFile, envelope)
	t.Cleanup(kms.SetDecryptFuncForTest(func(string, string) (string, error) { return plaintext, err }))
}

func TestLoadConfig_KMSDisabled(t *testing.T) {
	t.Setenv(kms.EnvEnable, "")
	c, err := LoadConfig(writeConf(t))
	require.NoError(t, err)
	assert.Equal(t, "bk_bcs", c.App.Code)
	assert.Equal(t, "origin-secret", c.App.Secret)
}

func TestLoadConfig_KMSOverrideAppSecret(t *testing.T) {
	cases := []struct {
		name       string
		plaintext  string
		wantSecret string
	}{
		{"project_manager first",
			`{"bkapp_id_secret":{"project_manager":{"app_secret":"pm"},"default":{"app_secret":"df"}}}`, "pm"},
		{"fallback to default",
			`{"bkapp_id_secret":{"default":{"app_code":"bk_bcs","app_secret":"df"}}}`, "df"},
		{"instance missing keeps origin",
			`{"bkapp_id_secret":{"monitor":{"app_secret":"mo"}}}`, "origin-secret"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			enableKMS(t, c.plaintext, nil)
			conf, err := LoadConfig(writeConf(t))
			require.NoError(t, err)
			assert.Equal(t, "bk_bcs", conf.App.Code)
			assert.Equal(t, c.wantSecret, conf.App.Secret)
		})
	}
}

func TestLoadConfig_KMSDecryptFailed(t *testing.T) {
	enableKMS(t, "", errors.New("bad key"))
	_, err := LoadConfig(writeConf(t))
	assert.Error(t, err)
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

func TestOverrideAMQPAddressFromKMS(t *testing.T) {
	const origin = "amqp://bcs:origin@mq:5672"
	cases := []struct {
		name, plaintext, want string
	}{
		{"uri replaces whole", `{"rabbitmq":{"project_manager":{"password":"p","uri":"amqp://u:p@other:5672"}}}`,
			"amqp://u:p@other:5672"},
		{"password", `{"rabbitmq":{"project_manager":{"username":"u","password":"p"}}}`, "amqp://u:p@mq:5672"},
		{"instance missing keeps origin", `{"rabbitmq":{"default":{"password":"p"}}}`, origin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enableKMS(t, tc.plaintext, nil)
			address := origin
			if err := overrideAMQPAddressFromKMS([]string{"project_manager"}, &address); err != nil {
				t.Fatal(err)
			}
			if address != tc.want {
				t.Fatalf("got %q, want %q", address, tc.want)
			}
		})
	}

	t.Run("disabled", func(t *testing.T) {
		t.Setenv(kms.EnvEnable, "")
		address := origin
		if err := overrideAMQPAddressFromKMS([]string{"project_manager"}, &address); err != nil || address != origin {
			t.Fatalf("disabled KMS must be a no-op, got %q err %v", address, err)
		}
	})
	t.Run("decrypt failed", func(t *testing.T) {
		enableKMS(t, "", errors.New("bad key"))
		address := origin
		if err := overrideAMQPAddressFromKMS([]string{"project_manager"}, &address); err == nil || address != origin {
			t.Fatalf("want error and origin kept, got %q err %v", address, err)
		}
	})
}

func TestLoadConfig_KMSTaskQueueAddr(t *testing.T) {
	f := filepath.Join(t.TempDir(), "conf.yaml")
	require.NoError(t, os.WriteFile(f, []byte(testAppYaml+`
taskConfig:
  address: amqp://bcs:origin@mq:5672
`), 0o600))
	enableKMS(t, `{"rabbitmq":{"project_manager":{"password":"kms-pwd"}}}`, nil)
	conf, err := LoadConfig(f)
	require.NoError(t, err)
	assert.Equal(t, "amqp://bcs:kms-pwd@mq:5672", conf.TaskConfig.QueueAddress)
	assert.Equal(t, "origin-secret", conf.App.Secret)
}

func TestLoadConfig_KMSOverrideMongo(t *testing.T) {
	f := filepath.Join(t.TempDir(), "conf.yaml")
	require.NoError(t, os.WriteFile(f, []byte(testAppYaml+`
mongo:
  username: origin-user
  password: origin
  encrypted: true
`), 0o600))
	enableKMS(t, `{"mongodb":{"project_manager":{"password":"kms-pwd"}}}`, nil)
	conf, err := LoadConfig(f)
	require.NoError(t, err)
	assert.Equal(t, "origin-user", conf.Mongo.Username)
	assert.Equal(t, "kms-pwd", conf.Mongo.Password)
	assert.False(t, conf.Mongo.Encrypted)
}

func TestLoadConfig_KMSOverrideBCSToken(t *testing.T) {
	for _, tc := range []struct {
		name, plaintext, want string
	}{
		{"project_manager first", `{"bcs":{"project_manager":{"token":"pm"},"gateway":{"token":"g"}}}`, "pm"},
		{"fallback to gateway", `{"bcs":{"gateway":{"token":"g"}}}`, "g"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := filepath.Join(t.TempDir(), "conf.yaml")
			require.NoError(t, os.WriteFile(f, []byte(testAppYaml+`
bcsGateway:
  token: origin
`), 0o600))
			enableKMS(t, tc.plaintext, nil)
			conf, err := LoadConfig(f)
			require.NoError(t, err)
			assert.Equal(t, tc.want, conf.BcsGateway.Token)
		})
	}
}
