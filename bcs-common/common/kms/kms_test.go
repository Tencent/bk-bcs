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

package kms

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testPrivateKey = "test-private-key"
	testEnvelope   = "test-envelope"
	testKind       = "bkapp_id_secret"
)

// testCred 模拟业务方自定义的凭据结构体
type testCred struct {
	AppCode   string `json:"app_code"`
	AppSecret string `json:"app_secret"`
}

// hasSecret 只接受 app_secret 非空的实例
func hasSecret(c testCred) bool { return c.AppSecret != "" }

// setup 准备一套启用 KMS 的环境：私钥、envelope 文件和解密桩，返回解密调用次数
func setup(t *testing.T, plaintext string, decryptErr error) *int {
	t.Helper()
	resetCache()

	dir := t.TempDir()
	envelopeFile := filepath.Join(dir, "envelope")
	if err := os.WriteFile(envelopeFile, []byte(testEnvelope+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvEnable, "true")
	t.Setenv(EnvPrivateKey, testPrivateKey)
	t.Setenv(EnvEnvelopeFile, envelopeFile)

	count := new(int)
	origDecrypt := decryptFunc
	decryptFunc = func(envelope, privateKey string) (string, error) {
		*count++
		if envelope != testEnvelope || privateKey != testPrivateKey {
			return "", fmt.Errorf("unexpected input")
		}
		return plaintext, decryptErr
	}

	t.Cleanup(func() {
		decryptFunc = origDecrypt
		resetCache()
	})
	return count
}

func TestEnabled(t *testing.T) {
	cases := map[string]bool{"": false, "false": false, "0": false, "yes": false,
		"true": true, "TRUE": true, "True": true, "1": true, "\ttrue\n": true}
	for v, want := range cases {
		t.Setenv(EnvEnable, v)
		if got := Enabled(); got != want {
			t.Errorf("ENABLE_KMS=%q: got %v, want %v", v, got, want)
		}
	}
}

func TestDisabled(t *testing.T) {
	count := setup(t, `{}`, nil)
	t.Setenv(EnvEnable, "")

	if _, err := Instances[testCred](testKind); !errors.Is(err, ErrNotEnabled) {
		t.Fatalf("Instances: want ErrNotEnabled, got %v", err)
	}
	if _, _, _, err := Lookup[testCred](testKind, nil, "default"); !errors.Is(err, ErrNotEnabled) {
		t.Fatalf("Lookup: want ErrNotEnabled, got %v", err)
	}
	if *count != 0 {
		t.Fatalf("disabled KMS must not decrypt, called %d times", *count)
	}
}

func TestInstances(t *testing.T) {
	setup(t, `{"bkapp_id_secret":{"default":{"app_code":"bk_bcs","app_secret":"s1"},"ui":{"app_secret":"s2"}},
		"mongodb":{"default":{"password":"p"}}}`, nil)

	apps, err := Instances[testCred](testKind)
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 2 || apps["default"].AppCode != "bk_bcs" || apps["default"].AppSecret != "s1" ||
		apps["ui"].AppSecret != "s2" {
		t.Fatalf("got %+v", apps)
	}

	// 同一份明文可以按不同结构体解析不同类型
	type mongo struct {
		Password string `json:"password"`
	}
	dbs, err := Instances[mongo]("mongodb")
	if err != nil {
		t.Fatal(err)
	}
	if dbs["default"].Password != "p" {
		t.Fatalf("got %+v", dbs)
	}

	// 类型不存在时返回空 map
	none, err := Instances[testCred]("not_exist")
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("want empty map, got %v %v", none, err)
	}
}

func TestLookup(t *testing.T) {
	const plaintext = `{"bkapp_id_secret":{
		"ui":{"app_code":"bk_bcs","app_secret":""},
		"default":{"app_code":"bk_bcs","app_secret":"default-secret"}}}`
	cases := []struct {
		name      string
		accept    func(testCred) bool
		instances []string
		wantName  string
		wantFound bool
	}{
		// monitor 不存在、ui 的 app_secret 为空，都应跳过，最终命中 default
		{"fallback by accept", hasSecret, []string{"monitor", "ui", "default"}, "default", true},
		// accept 为 nil 时只要实例存在就命中
		{"nil accept", nil, []string{"monitor", "ui", "default"}, "ui", true},
		{"instance missing", hasSecret, []string{"monitor"}, "", false},
		{"no instances", hasSecret, nil, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setup(t, plaintext, nil)
			v, name, found, err := Lookup(testKind, c.accept, c.instances...)
			if err != nil {
				t.Fatal(err)
			}
			if found != c.wantFound || name != c.wantName {
				t.Fatalf("got name=%q found=%v, want name=%q found=%v", name, found, c.wantName, c.wantFound)
			}
			if c.wantName == "default" && v.AppSecret != "default-secret" {
				t.Fatalf("got %+v", v)
			}
			if !found && v != (testCred{}) {
				t.Fatalf("want zero value when not found, got %+v", v)
			}
		})
	}
}

func TestDecryptOnce(t *testing.T) {
	count := setup(t, `{"bkapp_id_secret":{"default":{"app_secret":"s"}}}`, nil)
	for i := 0; i < 3; i++ {
		if _, _, _, err := Lookup[testCred](testKind, nil, "default"); err != nil {
			t.Fatal(err)
		}
	}
	if *count != 1 {
		t.Fatalf("decrypt called %d times, want 1", *count)
	}
}

func TestErrors(t *testing.T) {
	const plaintextSecret = "very-secret-value"
	cases := []struct {
		name     string
		prepare  func(t *testing.T)
		wantPart string
	}{
		{"private key missing", func(t *testing.T) {
			setup(t, "{}", nil)
			t.Setenv(EnvPrivateKey, "")
		}, EnvPrivateKey},
		{"envelope file missing", func(t *testing.T) {
			setup(t, "{}", nil)
			t.Setenv(EnvEnvelopeFile, filepath.Join(t.TempDir(), "not-exist"))
		}, "envelope"},
		{"envelope file empty", func(t *testing.T) {
			setup(t, "{}", nil)
			f := filepath.Join(t.TempDir(), "envelope")
			_ = os.WriteFile(f, []byte(" \n"), 0o600)
			t.Setenv(EnvEnvelopeFile, f)
		}, "envelope"},
		{"decrypt failed", func(t *testing.T) {
			setup(t, "", errors.New("hybrid decrypt: bad key"))
		}, "decrypt"},
		{"plaintext not json", func(t *testing.T) {
			setup(t, `{"bkapp_id_secret": `+plaintextSecret, nil)
		}, "json"},
		{"kind malformed", func(t *testing.T) {
			setup(t, `{"bkapp_id_secret":"`+plaintextSecret+`"}`, nil)
		}, testKind},
		{"instance malformed", func(t *testing.T) {
			setup(t, `{"bkapp_id_secret":{"default":{"app_secret":["`+plaintextSecret+`"]}}}`, nil)
		}, testKind},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.prepare(t)
			_, _, found, err := Lookup(testKind, hasSecret, "default")
			if err == nil || found {
				t.Fatalf("want error, got found=%v err=%v", found, err)
			}
			msg := err.Error()
			if !strings.Contains(msg, c.wantPart) {
				t.Fatalf("error %q should mention %q", msg, c.wantPart)
			}
			for _, sensitive := range []string{testPrivateKey, testEnvelope, plaintextSecret} {
				if strings.Contains(msg, sensitive) {
					t.Fatalf("error leaks sensitive value: %q", msg)
				}
			}
		})
	}
}

func TestSetDecryptFuncForTest(t *testing.T) {
	setup(t, `{}`, nil)
	restore := SetDecryptFuncForTest(func(string, string) (string, error) {
		return `{"bkapp_id_secret":{"default":{"app_secret":"stub"}}}`, nil
	})
	v, _, found, err := Lookup(testKind, hasSecret, "default")
	restore()
	if err != nil || !found || v.AppSecret != "stub" {
		t.Fatalf("got %+v found=%v err=%v", v, found, err)
	}
}
