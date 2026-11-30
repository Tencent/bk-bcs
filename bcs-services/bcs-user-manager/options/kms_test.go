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
	"github.com/go-sql-driver/mysql"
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

func TestAppSecretFromKMS_Disabled(t *testing.T) {
	t.Setenv(kms.EnvEnable, "")
	secret := "origin"
	if err := OverrideAppSecretFromKMS(KMSInstancesIAM, &secret); err != nil {
		t.Fatal(err)
	}
	if secret != "origin" {
		t.Fatalf("got %q, want origin", secret)
	}
}

func TestAppSecretFromKMS_Instances(t *testing.T) {
	for _, tc := range []struct {
		name      string
		instances []string
		plaintext string
		want      string
	}{
		{"iam global first", KMSInstancesIAM,
			bkAppPlaintext("default", "s1", "user_manager_iam", "s2"), "s1"},
		{"iam fallback", KMSInstancesIAM, bkAppPlaintext("user_manager_iam", "s2"), "s2"},
		{"cmdb", KMSInstancesCmdb, bkAppPlaintext("default", "s1", "user_manager_cmdb", "s3"), "s3"},
		{"cmdb no fallback", KMSInstancesCmdb, bkAppPlaintext("default", "s1"), "origin"},
		{"token notify", KMSInstancesTokenNotify,
			bkAppPlaintext("default", "s1", "token_notify", "s4"), "s4"},
		{"token notify no fallback", KMSInstancesTokenNotify, bkAppPlaintext("default", "s1"), "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			secret := "origin"
			if err := OverrideAppSecretFromKMS(tc.instances, &secret); err != nil {
				t.Fatal(err)
			}
			if secret != tc.want {
				t.Fatalf("got %q, want %q", secret, tc.want)
			}
		})
	}
}

func TestAppSecretFromKMS_DecryptFailed(t *testing.T) {
	enableKMSForTest(t, "", errors.New("bad key"))
	secret := "origin"
	if err := OverrideAppSecretFromKMS(KMSInstancesIAM, &secret); err == nil {
		t.Fatal("want error")
	}
	if secret != "origin" {
		t.Fatalf("secret changed on error: %q", secret)
	}
}

func TestOverrideMySQLDSNFromKMS(t *testing.T) {
	const origin = "bcs:origin@tcp(bcs-mysql:3306)/bcs?charset=utf8mb4&loc=Local&parseTime=True"
	cases := []struct {
		name      string
		plaintext string
		want      string
	}{
		{"dsn replaces whole", `{"mysql":{"user_manager":{"password":"p","dsn":"u:p@tcp(other:3306)/db"}}}`,
			"u:p@tcp(other:3306)/db"},
		{"password only", `{"mysql":{"user_manager":{"password":"kms-pwd"}}}`,
			"bcs:kms-pwd@tcp(bcs-mysql:3306)/bcs?charset=utf8mb4&loc=Local&parseTime=true"},
		{"username and password", `{"mysql":{"user_manager":{"username":"kms","password":"p@ss:/"}}}`,
			"kms:p@ss:/@tcp(bcs-mysql:3306)/bcs?charset=utf8mb4&loc=Local&parseTime=true"},
		{"instance missing keeps origin", `{"mysql":{"helm_migration":{"password":"x"}}}`, origin},
		{"empty instance keeps origin", `{"mysql":{"user_manager":{}}}`, origin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			dsn := origin
			if err := OverrideMySQLDSNFromKMS(&dsn); err != nil {
				t.Fatal(err)
			}
			// FormatDSN 会调整参数顺序，按解析结果比较
			if normalizeDSN(t, dsn) != normalizeDSN(t, tc.want) {
				t.Fatalf("got %q, want %q", dsn, tc.want)
			}
		})
	}
}

// normalizeDSN 解析后重新格式化，消除参数顺序等差异
func normalizeDSN(t *testing.T, dsn string) string {
	t.Helper()
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse dsn %q failed: %v", dsn, err)
	}
	return cfg.FormatDSN()
}

func TestMySQLDSNFromKMS_Disabled(t *testing.T) {
	t.Setenv(kms.EnvEnable, "")
	dsn := "origin"
	if err := OverrideMySQLDSNFromKMS(&dsn); err != nil || dsn != "origin" {
		t.Fatalf("disabled KMS must be a no-op, dsn=%q err=%v", dsn, err)
	}
}

func TestMySQLDSNFromKMS_Errors(t *testing.T) {
	t.Run("decrypt failed", func(t *testing.T) {
		enableKMSForTest(t, "", errors.New("bad key"))
		dsn := "origin"
		if err := OverrideMySQLDSNFromKMS(&dsn); err == nil || dsn != "origin" {
			t.Fatalf("want error and origin kept, dsn=%q err=%v", dsn, err)
		}
	})
	t.Run("invalid configured dsn not leaked", func(t *testing.T) {
		enableKMSForTest(t, `{"mysql":{"user_manager":{"password":"p"}}}`, nil)
		dsn := "secret-garbage-dsn"
		err := OverrideMySQLDSNFromKMS(&dsn)
		if err == nil || strings.Contains(err.Error(), "secret-garbage") {
			t.Fatalf("want error without dsn content, got %v", err)
		}
	})
}

func TestOverrideRedisFromKMS(t *testing.T) {
	const origin = "redis://:origin@redis:6379/0"
	cases := []struct {
		name, plaintext, dsn, wantDSN, wantPwd string
	}{
		{"dsn replaces whole", `{"redis":{"user_manager":{"password":"p","dsn":"redis://:p@other:6379/1"}}}`,
			origin, "redis://:p@other:6379/1", "origin"},
		{"password into dsn and config", `{"redis":{"user_manager":{"password":"kms"}}}`,
			origin, "redis://:kms@redis:6379/0", "kms"},
		{"password escaped", `{"redis":{"user_manager":{"password":"p@ss:/w"}}}`,
			origin, "redis://:p%40ss%3A%2Fw@redis:6379/0", "p@ss:/w"},
		{"dsn without auth", `{"redis":{"user_manager":{"password":"kms"}}}`,
			"redis://redis:6379/0", "redis://:kms@redis:6379/0", "kms"},
		{"empty dsn uses redis_config only", `{"redis":{"user_manager":{"password":"kms"}}}`, "", "", "kms"},
		{"no fallback to default", `{"redis":{"default":{"password":"d"}}}`, origin, origin, "origin"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			dsn, pwd := tc.dsn, "origin"
			if err := OverrideRedisFromKMS(&dsn, &pwd); err != nil {
				t.Fatal(err)
			}
			if dsn != tc.wantDSN || pwd != tc.wantPwd {
				t.Fatalf("got %q/%q, want %q/%q", dsn, pwd, tc.wantDSN, tc.wantPwd)
			}
		})
	}

	// 替换后能被标准库正确解析出原始密码
	u, err := url.Parse("redis://:p%40ss%3A%2Fw@redis:6379/0")
	if p, _ := u.User.Password(); err != nil || p != "p@ss:/w" {
		t.Fatalf("parse escaped dsn failed: %v %q", err, p)
	}

	t.Run("disabled", func(t *testing.T) {
		t.Setenv(kms.EnvEnable, "")
		dsn, pwd := origin, "origin"
		if err := OverrideRedisFromKMS(&dsn, &pwd); err != nil || dsn != origin || pwd != "origin" {
			t.Fatalf("disabled KMS must be a no-op: %q/%q %v", dsn, pwd, err)
		}
	})
	t.Run("invalid dsn not leaked", func(t *testing.T) {
		enableKMSForTest(t, `{"redis":{"user_manager":{"password":"kms"}}}`, nil)
		dsn, pwd := "secret-garbage", "origin"
		err := OverrideRedisFromKMS(&dsn, &pwd)
		if err == nil || strings.Contains(err.Error(), "secret-garbage") {
			t.Fatalf("want error without dsn content, got %v", err)
		}
	})
}

func TestOverrideBCSTokensFromKMS(t *testing.T) {
	newOp := func() *UserManagerOptions {
		op := &UserManagerOptions{}
		op.BootStrapUsers = []BootStrapUser{{Name: "admin", UserType: "admin", Token: "origin"},
			{Name: "saas", UserType: "saas", Token: "origin"}}
		op.BcsAPI.Token = "origin"
		return op
	}
	for _, tc := range []struct {
		name, plaintext, wantAdmin, wantAPI string
	}{
		{"component first", `{"bcs":{"user_manager_admin":{"token":"a"},"user_manager_gateway":{"token":"u"},` +
			`"gateway":{"token":"g"}}}`, "a", "u"},
		{"fallback to gateway", `{"bcs":{"gateway":{"token":"g"}}}`, "g", "g"},
		{"none", `{"bcs":{"other":{"token":"x"}}}`, "origin", "origin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enableKMSForTest(t, tc.plaintext, nil)
			op := newOp()
			if err := OverrideBCSTokensFromKMS(op); err != nil {
				t.Fatal(err)
			}
			if op.BootStrapUsers[0].Token != tc.wantAdmin || op.BcsAPI.Token != tc.wantAPI {
				t.Fatalf("admin=%q api=%q, want %q/%q", op.BootStrapUsers[0].Token, op.BcsAPI.Token,
					tc.wantAdmin, tc.wantAPI)
			}
			// 非 admin 用户不受影响
			if op.BootStrapUsers[1].Token != "origin" {
				t.Fatalf("non-admin user token changed: %q", op.BootStrapUsers[1].Token)
			}
		})
	}
}
