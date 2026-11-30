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
	"fmt"
	"log"

	"github.com/Tencent/bk-bcs/bcs-common/common/kms"

	"github.com/Tencent/bk-bcs/bcs-services/bcs-bkcmdb-synchronizer/internal/pkg/option"
)

// kmsKindBkApp KMS 中蓝鲸应用身份凭据类型
const kmsKindBkApp = "bkapp_id_secret"

// kmsInstanceSynchronizer bcs-bkcmdb-synchronizer 专属凭据对应的 KMS 实例
const kmsInstanceSynchronizer = "cmdb_synchronizer"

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

// InitFromKMS 启用 KMS 时用 KMS 中的凭据覆盖配置，须在 DecryptCMOption 之后调用（KMS 中为明文）：
//   - app_secret：cmdb 与 bkUser 在 chart 中共用 env.cmdb.* 的取值，对应同一个实例；
//   - rabbitmq：账号密码，原配置中的密码会被 DecryptCMOption 解密；
//   - bcs token：bcsapi.bearer_token / project_token，原配置中的值会被 DecryptCMOption 解密
func InitFromKMS(opt *option.BkcmdbSynchronizerOption) error {
	if err := overrideAppSecretFromKMS([]string{kmsInstanceSynchronizer},
		&opt.CMDB.AppSecret, &opt.BkUser.AppSecret); err != nil {
		return err
	}
	if err := overrideRabbitMQFromKMS([]string{kmsInstanceSynchronizer},
		&opt.RabbitMQ.Username, &opt.RabbitMQ.Password); err != nil {
		return err
	}
	// bcsapi.bearer_token：env.bcsapi.bearerToken 优先，回退 global 网关 token
	if err := overrideBCSTokenFromKMS([]string{kmsInstanceSynchronizer, kmsInstanceGateway},
		&opt.Bcsapi.BearerToken); err != nil {
		return err
	}
	// bcsapi.project_username / project_token：env.bcsapi.projectUsername / projectToken
	return overrideBCSProjectFromKMS(&opt.Bcsapi.ProjectUsername, &opt.Bcsapi.ProjectToken)
}

// kmsKindRabbitMQ KMS 中 RabbitMQ 凭据类型
const kmsKindRabbitMQ = "rabbitmq"

// kmsRabbitMQ KMS 中的 RabbitMQ 凭据，只取程序使用的明文账号密码；
// legacy_password / password_encrypted 为 chart 旧载荷，程序不读取
type kmsRabbitMQ struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// overrideRabbitMQFromKMS 启用 KMS 时用 KMS 中非空的账号密码覆盖 *username / *password；
// 未启用时不做任何处理，实例找不到时保留原值
func overrideRabbitMQFromKMS(instances []string, username, password *string) error {
	if !kms.Enabled() {
		return nil
	}
	cred, _, found, err := kms.Lookup(kmsKindRabbitMQ,
		func(c kmsRabbitMQ) bool { return c.Username != "" || c.Password != "" }, instances...)
	if err != nil {
		return fmt.Errorf("override rabbitmq from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance found in %v, keep configured rabbitmq username/password",
			kmsKindRabbitMQ, instances)
		return nil
	}
	if cred.Username != "" {
		*username = cred.Username
	}
	if cred.Password != "" {
		*password = cred.Password
	}
	return nil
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

// overrideBCSProjectFromKMS 启用 KMS 时用 bcs.cmdb_project 中非空的 username / token 覆盖项目接口账号；
// 未启用时不做任何处理，实例找不到时保留原值
func overrideBCSProjectFromKMS(username, token *string) error {
	if !kms.Enabled() {
		return nil
	}
	instances := []string{"cmdb_project"}
	cred, _, found, err := kms.Lookup(kmsKindBCS,
		func(c kmsBCS) bool { return c.Username != "" || c.Token != "" }, instances...)
	if err != nil {
		return fmt.Errorf("override bcs project token from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance found in %v, keep configured project username/token", kmsKindBCS, instances)
		return nil
	}
	if cred.Username != "" {
		*username = cred.Username
	}
	if cred.Token != "" {
		*token = cred.Token
	}
	return nil
}
