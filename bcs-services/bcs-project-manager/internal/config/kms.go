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
	"net/url"
	"strings"

	"github.com/Tencent/bk-bcs/bcs-common/common/kms"
)

// kmsKindBkApp KMS 中蓝鲸应用身份凭据类型
const kmsKindBkApp = "bkapp_id_secret"

// kmsInstanceProjectManager bcs-project-manager 专属凭据对应的 KMS 实例
const kmsInstanceProjectManager = "project_manager"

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

// initFromKMS 启用 KMS 时用 KMS 中的凭据覆盖配置；
// 实例优先级与 chart 一致：svcConf.app.* 优先，回退 global.bkAPP
func (conf *ProjectConfig) initFromKMS() error {
	if err := overrideAppSecretFromKMS([]string{kmsInstanceProjectManager, "default"}, &conf.App.Secret); err != nil {
		return err
	}
	// taskConfig.address：程序中原样使用，不做解密
	if err := overrideAMQPAddressFromKMS([]string{kmsInstanceProjectManager}, &conf.TaskConfig.QueueAddress); err != nil {
		return err
	}
	// mongo：KMS 中为明文，覆盖密码后关闭 encrypted
	overridden, err := overrideMongoFromKMS([]string{kmsInstanceProjectManager},
		&conf.Mongo.Username, &conf.Mongo.Password)
	if err != nil {
		return err
	}
	if overridden {
		conf.Mongo.Encrypted = false
	}
	// bcsGateway.token：svcConf.bcsGateway.token 优先，回退 global 网关 token（环境变量 gatewayToken）
	return overrideBCSTokenFromKMS([]string{kmsInstanceProjectManager, kmsInstanceGateway}, &conf.BcsGateway.Token)
}

// kmsKindRabbitMQ KMS 中 RabbitMQ 凭据类型
const kmsKindRabbitMQ = "rabbitmq"

// kmsRabbitMQ KMS 中的 RabbitMQ 凭据，只取程序使用的明文字段；
// legacy_password / password_encrypted 为 chart 旧载荷，程序不读取
type kmsRabbitMQ struct {
	Username string `json:"username"`
	Password string `json:"password"`
	URI      string `json:"uri"`
}

// lookupRabbitMQFromKMS 按 instances 顺序取第一个有内容的 RabbitMQ 实例；找不到时告警，found 为 false
func lookupRabbitMQFromKMS(instances []string) (kmsRabbitMQ, bool, error) {
	cred, _, found, err := kms.Lookup(kmsKindRabbitMQ, func(c kmsRabbitMQ) bool {
		return c.Username != "" || c.Password != "" || c.URI != ""
	}, instances...)
	if err != nil {
		return cred, false, fmt.Errorf("override rabbitmq from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance found in %v, keep configured rabbitmq address", kmsKindRabbitMQ, instances)
	}
	return cred, found, nil
}

// replaceAMQPUserinfo 把 address（scheme://user:password@host...）中的账号密码换成非空的 username / password，
// 其余部分原样保留；替换进去的账号密码做 URL 转义，未替换的部分不做任何转换。
// chart 拼出的地址不做转义，不能用 url.Parse 解析，这里按 "://" 与最后一个 "@" 切分；错误信息不含地址内容。
func replaceAMQPUserinfo(address, username, password string) (string, error) {
	schemeEnd := strings.Index(address, "://")
	at := strings.LastIndex(address, "@")
	if schemeEnd < 0 || at < schemeEnd+3 {
		return "", fmt.Errorf("override rabbitmq from kms failed: configured address has no userinfo")
	}
	user, pwd, _ := strings.Cut(address[schemeEnd+3:at], ":")
	if username != "" {
		user = url.User(username).String()
	}
	if password != "" {
		// url.UserPassword("", p).String() 的结果为 ":<转义后的密码>"
		pwd = strings.TrimPrefix(url.UserPassword("", password).String(), ":")
	}
	return address[:schemeEnd+3] + user + ":" + pwd + address[at:], nil
}

// overrideAMQPAddressFromKMS 启用 KMS 时用 KMS 中的 RabbitMQ 凭据覆盖 *address：
// 实例中 uri 非空时整体替换，否则替换地址中的账号密码。未启用时不做任何处理，实例找不到时保留原值。
func overrideAMQPAddressFromKMS(instances []string, address *string) error {
	if !kms.Enabled() {
		return nil
	}
	cred, found, err := lookupRabbitMQFromKMS(instances)
	if err != nil || !found {
		return err
	}
	if cred.URI != "" {
		*address = cred.URI
		return nil
	}
	if cred.Username == "" && cred.Password == "" {
		return nil
	}
	newAddress, err := replaceAMQPUserinfo(*address, cred.Username, cred.Password)
	if err != nil {
		return err
	}
	*address = newAddress
	return nil
}

// kmsKindMongoDB KMS 中 MongoDB 凭据类型
const kmsKindMongoDB = "mongodb"

// kmsMongoDB KMS 中的 MongoDB 凭据，只取程序使用的明文账号密码；
// legacy_password / password_encrypted 为 chart 旧载荷，程序不读取
type kmsMongoDB struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// overrideMongoFromKMS 启用 KMS 时，按 instances 顺序取第一个有内容的 MongoDB 实例，用非空字段覆盖 *username / *password；
// 返回密码是否被覆盖（KMS 中为明文，调用方需据此关闭原有的密码解密）。未启用时不做任何处理，实例找不到时保留原值
func overrideMongoFromKMS(instances []string, username, password *string) (bool, error) {
	if !kms.Enabled() {
		return false, nil
	}
	cred, _, found, err := kms.Lookup(kmsKindMongoDB,
		func(c kmsMongoDB) bool { return c.Username != "" || c.Password != "" }, instances...)
	if err != nil {
		return false, fmt.Errorf("override mongodb from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance found in %v, keep configured mongodb username/password",
			kmsKindMongoDB, instances)
		return false, nil
	}
	if cred.Username != "" {
		*username = cred.Username
	}
	if cred.Password != "" {
		*password = cred.Password
	}
	return cred.Password != "", nil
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
