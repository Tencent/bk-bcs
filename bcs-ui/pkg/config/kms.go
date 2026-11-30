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
	"fmt"
	"log"

	"github.com/Tencent/bk-bcs/bcs-common/common/kms"
)

// kmsKindBkApp KMS 中蓝鲸应用身份凭据类型
const kmsKindBkApp = "bkapp_id_secret"

// kmsBkApp KMS 中的蓝鲸应用身份凭据，只取需要覆盖的 app_secret
type kmsBkApp struct {
	AppSecret string `json:"app_secret"`
}

// overrideAppSecretFromKMS 启用 KMS 时，按 instances 顺序取第一个 app_secret 非空的实例，覆盖 secrets 指向的全部字段；
// 未启用时不做任何处理，实例都找不到时保留原值。
// 调用时日志组件可能尚未初始化，告警使用标准库 log 输出，且不含凭据值。
func overrideAppSecretFromKMS(instances []string, secrets ...*string) error {
	if !kms.Enabled() {
		return nil
	}
	app, _, found, err := kms.Lookup(kmsKindBkApp,
		func(a kmsBkApp) bool { return a.AppSecret != "" }, instances...)
	if err != nil {
		return fmt.Errorf("override app_secret from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance with app_secret found in %v, keep configured app_secret",
			kmsKindBkApp, instances)
		return nil
	}
	for _, s := range secrets {
		*s = app.AppSecret
	}
	return nil
}

// initFromKMS 启用 KMS 时用 KMS 中的凭据覆盖配置，须在环境变量兜底之后调用，实例优先级与 chart 一致：
//   - app_secret：ui 专属优先，回退 default；
//   - bcs token：config.bcs_conf.token 优先，回退 global 网关 token（环境变量 BCS_APIGW_TOKEN）
func (c *Configuration) initFromKMS() error {
	if err := overrideAppSecretFromKMS([]string{"ui", "default"}, &c.Base.AppSecret); err != nil {
		return err
	}
	return overrideBCSTokenFromKMS([]string{"ui", kmsInstanceGateway}, &c.BCS.Token)
}

// kmsKindBCS KMS 中 BCS 接口凭据类型
const kmsKindBCS = "bcs"

// kmsInstanceGateway 全局 BCS 网关 token（global.env.BK_BCS_gatewayToken）对应的实例
const kmsInstanceGateway = "gateway"

// kmsBCS KMS 中的 BCS 接口凭据
type kmsBCS struct {
	Username string `json:"username"`
	Token    string `json:"token"`
}

// overrideBCSTokenFromKMS 启用 KMS 时，按 instances 顺序取第一个 token 非空的 BCS 实例，覆盖 tokens 指向的全部字段；
// 未启用时不做任何处理，实例都找不到时保留原值
func overrideBCSTokenFromKMS(instances []string, tokens ...*string) error {
	if !kms.Enabled() {
		return nil
	}
	cred, _, found, err := kms.Lookup(kmsKindBCS, func(c kmsBCS) bool { return c.Token != "" }, instances...)
	if err != nil {
		return fmt.Errorf("override bcs token from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance with token found in %v, keep configured token", kmsKindBCS, instances)
		return nil
	}
	for _, t := range tokens {
		*t = cred.Token
	}
	return nil
}
