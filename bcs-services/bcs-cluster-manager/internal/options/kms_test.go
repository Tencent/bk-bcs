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

package options

import (
	"encoding/json"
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

// bkAppPlaintext 生成只含 bkapp_id_secret 的明文，参数为 实例名, app_secret 交替排列
func bkAppPlaintext(kv ...string) string {
	instances := map[string]map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		instances[kv[i]] = map[string]string{"app_code": "bk_bcs", "app_secret": kv[i+1]}
	}
	b, _ := json.Marshal(map[string]any{"bkapp_id_secret": instances})
	return string(b)
}

// newKMSTestOption 返回所有 app_secret 均为 origin 的配置，以及除 iam 外各组件 app_secret 的指针
func newKMSTestOption() (*ClusterManagerOptions, map[string]*string) {
	opt := &ClusterManagerOptions{}
	comps := map[string]*string{
		"bkOps": &opt.BKOps.AppSecret, "cmdb": &opt.Cmdb.AppSecret, "passcc": &opt.Passcc.AppSecret,
		"alarm": &opt.Alarm.AppSecret, "gse": &opt.Gse.AppSecret, "job": &opt.Job.AppSecret,
		"nodeman": &opt.NodeMan.AppSecret, "bkUser": &opt.BkUser.AppSecret,
	}
	for _, s := range comps {
		*s = "origin"
	}
	opt.IAM.AppSecret = "origin"
	return opt, comps
}

func TestInitFromKMS_Disabled(t *testing.T) {
	t.Setenv(kms.EnvEnable, "")
	opt, comps := newKMSTestOption()
	if err := opt.InitFromKMS(); err != nil {
		t.Fatal(err)
	}
	for name, s := range comps {
		if *s != "origin" {
			t.Fatalf("%s: got %q, want origin", name, *s)
		}
	}
	if opt.IAM.AppSecret != "origin" {
		t.Fatalf("iam: got %q, want origin", opt.IAM.AppSecret)
	}
}

func TestInitFromKMS_Override(t *testing.T) {
	for _, tc := range []struct {
		name      string
		plaintext string
		wantComp  string
		wantIAM   string
	}{
		{"all present", bkAppPlaintext("default", "d", "cluster_manager", "c", "cluster_manager_iam", "i"), "d", "i"},
		{"iam fallback to default", bkAppPlaintext("default", "d", "cluster_manager", "c"), "d", "d"},
		{"fallback to cluster_manager", bkAppPlaintext("cluster_manager", "c"), "c", "c"},
		{"only iam", bkAppPlaintext("cluster_manager_iam", "i"), "origin", "i"},
		{"none", bkAppPlaintext("other", "o"), "origin", "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			opt, comps := newKMSTestOption()
			if err := opt.InitFromKMS(); err != nil {
				t.Fatal(err)
			}
			for name, s := range comps {
				if *s != tc.wantComp {
					t.Fatalf("%s: got %q, want %q", name, *s, tc.wantComp)
				}
			}
			if opt.IAM.AppSecret != tc.wantIAM {
				t.Fatalf("iam: got %q, want %q", opt.IAM.AppSecret, tc.wantIAM)
			}
		})
	}
}

func TestInitFromKMS_DecryptFailed(t *testing.T) {
	enableKMSForTest(t, "", errors.New("bad key"))
	opt, _ := newKMSTestOption()
	if err := opt.InitFromKMS(); err == nil {
		t.Fatal("want error")
	}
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
		{"uri replaces whole", `{"rabbitmq":{"cluster_manager":{"password":"p","uri":"amqp://u:p@other:5672"}}}`,
			"amqp://u:p@other:5672"},
		{"password", `{"rabbitmq":{"cluster_manager":{"username":"u","password":"p"}}}`, "amqp://u:p@mq:5672"},
		{"instance missing keeps origin", `{"rabbitmq":{"default":{"password":"p"}}}`, origin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			address := origin
			if err := overrideAMQPAddressFromKMS([]string{"cluster_manager"}, &address); err != nil {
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
		if err := overrideAMQPAddressFromKMS([]string{"cluster_manager"}, &address); err != nil || address != origin {
			t.Fatalf("disabled KMS must be a no-op, got %q err %v", address, err)
		}
	})
	t.Run("decrypt failed", func(t *testing.T) {
		enableKMSForTest(t, "", errors.New("bad key"))
		address := origin
		if err := overrideAMQPAddressFromKMS([]string{"cluster_manager"}, &address); err == nil || address != origin {
			t.Fatalf("want error and origin kept, got %q err %v", address, err)
		}
	})
}

func TestInitFromKMS_Broker(t *testing.T) {
	enableKMSForTest(t, `{"rabbitmq":{"cluster_manager":{"password":"kms-pwd"},"default":{"password":"x"}}}`, nil)
	opt, _ := newKMSTestOption()
	opt.Broker.QueueAddress = "amqp://bcs:origin@mq:5672"
	if err := opt.InitFromKMS(); err != nil {
		t.Fatal(err)
	}
	if opt.Broker.QueueAddress != "amqp://bcs:kms-pwd@mq:5672" {
		t.Fatalf("got %q", opt.Broker.QueueAddress)
	}
}

func TestInitFromKMS_Mongo(t *testing.T) {
	for _, tc := range []struct {
		name, plaintext, wantUser, wantPwd string
		wantEncrypted                      bool
	}{
		{"both", `{"mongodb":{"cluster_manager":{"username":"u","password":"p"}}}`, "u", "p", false},
		{"password only", `{"mongodb":{"cluster_manager":{"password":"p"}}}`, "origin-user", "p", false},
		{"username only keeps encrypted", `{"mongodb":{"cluster_manager":{"username":"u"}}}`, "u", "origin", true},
		{"no fallback to default", `{"mongodb":{"default":{"password":"d"}}}`, "origin-user", "origin", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			opt, _ := newKMSTestOption()
			opt.Broker.QueueAddress = "amqp://bcs:origin@mq:5672"
			opt.Mongo.Username, opt.Mongo.Password = "origin-user", "origin"
			if err := opt.InitFromKMS(); err != nil {
				t.Fatal(err)
			}
			if opt.Mongo.Username != tc.wantUser || opt.Mongo.Password != tc.wantPwd {
				t.Fatalf("got %q/%q, want %q/%q", opt.Mongo.Username, opt.Mongo.Password, tc.wantUser, tc.wantPwd)
			}
		})
	}
}

func TestInitFromKMS_BCSTokens(t *testing.T) {
	for _, tc := range []struct {
		name, plaintext                     string
		wantPeer, wantCA, wantUser, wantLog string
	}{
		{"all", `{"bcs":{"cluster_manager_peer":{"token":"p"},"cluster_manager_ca":{"token":"ca"},"gateway":{"token":"g"}}}`,
			"p", "ca", "g", "g"},
		{"ca fallback to gateway, peer no fallback", `{"bcs":{"gateway":{"token":"g"}}}`, "origin", "g", "g", "g"},
		{"none", `{"bcs":{"other":{"token":"x"}}}`, "origin", "origin", "origin", "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			opt, _ := newKMSTestOption()
			opt.Broker.QueueAddress = "amqp://bcs:origin@mq:5672"
			opt.Tunnel.PeerToken, opt.ComponentDeploy.Token = "origin", "origin"
			opt.UserManager.Token, opt.ComponentDeploy.LogCollector.Token = "origin", "origin"
			if err := opt.InitFromKMS(); err != nil {
				t.Fatal(err)
			}
			got := []string{opt.Tunnel.PeerToken, opt.ComponentDeploy.Token, opt.UserManager.Token,
				opt.ComponentDeploy.LogCollector.Token}
			want := []string{tc.wantPeer, tc.wantCA, tc.wantUser, tc.wantLog}
			for i := range got {
				if got[i] != want[i] {
					t.Fatalf("got %v, want %v", got, want)
				}
			}
		})
	}
}
