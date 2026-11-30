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

// Package kms 从蓝鲸 KMS 下发的 envelope 中解密运行时凭据，供各服务覆盖自身配置。
//
// 凭据由 ESO 同步为 K8S Secret，私钥以环境变量注入，envelope 以文件挂载。
// 明文为 JSON，按“凭据类型 → 实例名 → 字段”组织，例如：
//
//	{"bkapp_id_secret": {"default": {"app_code": "bk_bcs", "app_secret": "xxx"}}}
//
// 本包只负责读取、解密、缓存和按实例查找，不感知任何具体凭据类型和字段。
// 凭据结构体、实例优先级以及覆盖到哪个配置字段，由各服务自行定义，例如：
//
//	type bkApp struct {
//		AppSecret string `json:"app_secret"`
//	}
//
//	if kms.Enabled() {
//		app, _, found, err := kms.Lookup("bkapp_id_secret",
//			func(a bkApp) bool { return a.AppSecret != "" }, "project_manager", "default")
//		if err != nil {
//			return err
//		}
//		if found {
//			conf.App.Secret = app.AppSecret
//		}
//	}
//
// 私钥、envelope、明文和凭据值不会出现在本包返回的错误信息中。
package kms

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/TencentBlueKing/bk-kms-sdk/go/decrypt"
)

const (
	// EnvEnable 是否启用 KMS，取值 true（不区分大小写）或 1 时启用
	EnvEnable = "ENABLE_KMS"
	// EnvPrivateKey 解密 envelope 的私钥
	EnvPrivateKey = "BK_BCS_KMS_PRIVATE_KEY"
	// EnvEnvelopeFile envelope 文件路径，未设置时使用 DefaultEnvelopeFile
	EnvEnvelopeFile = "BK_BCS_KMS_ENVELOPE_FILE"
	// DefaultEnvelopeFile envelope 默认挂载路径
	DefaultEnvelopeFile = "/etc/secrets/bcs-kms/envelope"
)

var (
	// decryptFunc 解密函数，测试中替换为桩
	decryptFunc = decrypt.Decrypt

	mu     sync.Mutex
	cached *runtimeConfig
)

// ErrNotEnabled 未启用 KMS 时查询凭据返回的错误，调用方应先用 Enabled 判断
var ErrNotEnabled = errors.New("kms: not enabled")

// runtimeConfig 解密后的凭据：凭据类型 → 该类型下全部实例的原始 JSON
type runtimeConfig struct {
	kinds map[string]json.RawMessage
}

// Enabled 是否启用 KMS
func Enabled() bool {
	v := strings.TrimSpace(os.Getenv(EnvEnable))
	return v == "1" || strings.EqualFold(v, "true")
}

// load 读取并解密凭据，成功结果在进程内缓存，只解密一次
func load() (*runtimeConfig, error) {
	mu.Lock()
	defer mu.Unlock()
	if cached != nil {
		return cached, nil
	}

	privateKey := strings.TrimSpace(os.Getenv(EnvPrivateKey))
	if privateKey == "" {
		return nil, fmt.Errorf("kms: env %s is empty", EnvPrivateKey)
	}

	envelopeFile := strings.TrimSpace(os.Getenv(EnvEnvelopeFile))
	if envelopeFile == "" {
		envelopeFile = DefaultEnvelopeFile
	}
	raw, err := os.ReadFile(envelopeFile)
	if err != nil {
		// os.PathError 只含路径和系统错误，不含文件内容
		return nil, fmt.Errorf("kms: read envelope file failed: %w", err)
	}
	envelope := strings.TrimSpace(string(raw))
	if envelope == "" {
		return nil, fmt.Errorf("kms: envelope file %s is empty", envelopeFile)
	}

	plaintext, err := decryptFunc(envelope, privateKey)
	if err != nil {
		// SDK 错误只描述失败环节（base64 / pem / 解密），不含密钥和密文
		return nil, fmt.Errorf("kms: decrypt envelope failed: %w", err)
	}

	kinds := map[string]json.RawMessage{}
	if err := json.Unmarshal([]byte(plaintext), &kinds); err != nil {
		// 不透传 json 错误原文，避免带出明文片段
		return nil, fmt.Errorf("kms: parse plaintext as json object failed%s", jsonErrOffset(err))
	}

	cached = &runtimeConfig{kinds: kinds}
	return cached, nil
}

// Instances 解析凭据类型 kind 下的全部实例，T 为各服务自定义的凭据结构体。
//
// 类型不存在时返回空 map；未启用 KMS 时返回 ErrNotEnabled；
// 读取、解密或解析失败时返回 error，调用方应终止启动。
func Instances[T any](kind string) (map[string]T, error) {
	if !Enabled() {
		return nil, ErrNotEnabled
	}
	cfg, err := load()
	if err != nil {
		return nil, err
	}
	result := map[string]T{}
	raw, ok := cfg.kinds[kind]
	if !ok {
		return result, nil
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("kms: parse %s failed%s", kind, jsonErrOffset(err))
	}
	return result, nil
}

// Lookup 按 instances 顺序，在凭据类型 kind 下查找第一个存在且被 accept 接受的实例。
//
// accept 为 nil 时只要实例存在即接受。返回命中的凭据和实例名；都未命中时 found 为 false、err 为 nil，
// 由调用方决定保留原值还是报错。其余错误语义同 Instances。
func Lookup[T any](kind string, accept func(T) bool, instances ...string) (value T, instance string, found bool,
	err error) {
	all, err := Instances[T](kind)
	if err != nil {
		return value, "", false, err
	}
	for _, name := range instances {
		v, ok := all[name]
		if !ok || (accept != nil && !accept(v)) {
			continue
		}
		return v, name, true, nil
	}
	return value, "", false, nil
}

// jsonErrOffset 只提取 json 错误的位置，不输出错误原文
func jsonErrOffset(err error) string {
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return fmt.Sprintf(" at offset %d", syntaxErr.Offset)
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return fmt.Sprintf(" at offset %d: unexpected %s", typeErr.Offset, typeErr.Value)
	}
	return ""
}

// SetDecryptFuncForTest 替换解密函数并清空缓存，返回恢复函数。仅供接入服务的单元测试使用，
// 业务代码禁止调用。
func SetDecryptFuncForTest(f func(envelope, privateKey string) (string, error)) (restore func()) {
	mu.Lock()
	orig := decryptFunc
	decryptFunc = f
	cached = nil
	mu.Unlock()
	return func() {
		mu.Lock()
		decryptFunc = orig
		cached = nil
		mu.Unlock()
	}
}

// resetCache 清空缓存，仅用于测试
func resetCache() {
	mu.Lock()
	defer mu.Unlock()
	cached = nil
}
