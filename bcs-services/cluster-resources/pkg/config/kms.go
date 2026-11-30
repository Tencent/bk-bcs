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

// kmsInstanceClusterResources cluster-resources 专属凭据对应的 KMS 实例
const kmsInstanceClusterResources = "cluster_resources"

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

// initFromKMS 启用 KMS 时用 KMS 中的凭据覆盖配置，须在环境变量兜底之后调用：
//   - app_secret：cluster_resources 专属优先，回退 default，与 chart 一致；
//   - redis：svcConf.redis.password 优先，回退 storage.redis.password（环境变量 REDIS_PASSWORD）；
//   - mongo：svcConf.mongo.*，须在 initMongo 之后；
//   - bcs token：crGlobal.bcsApiGW.authToken，须在 initAuthToken 之后
func (c *ClusterResourcesConf) initFromKMS() error {
	if err := overrideAppSecretFromKMS([]string{kmsInstanceClusterResources, "default"},
		&c.Global.Basic.AppSecret); err != nil {
		return err
	}
	if err := overrideRedisPasswordFromKMS([]string{kmsInstanceClusterResources, "cluster_resources_storage"},
		&c.Redis.Password); err != nil {
		return err
	}
	// mongo：KMS 中为明文，覆盖密码后关闭 encrypted
	overridden, err := overrideMongoFromKMS([]string{kmsInstanceClusterResources}, &c.Mongo.Username, &c.Mongo.Password)
	if err != nil {
		return err
	}
	if overridden {
		c.Mongo.Encrypted = false
	}
	// bcs token：readAuthTokenFromEnv 时 chart 使用 global 网关 token，否则使用 crGlobal.bcsApiGW.authToken
	tokenInstances := []string{kmsInstanceClusterResources}
	if c.Global.BCSAPIGW.ReadAuthTokenFromEnv {
		tokenInstances = []string{kmsInstanceGateway}
	}
	return overrideBCSTokenFromKMS(tokenInstances, &c.Global.BCSAPIGW.AuthToken)
}

// kmsKindRedis KMS 中 Redis 凭据类型
const kmsKindRedis = "redis"

// kmsRedis KMS 中的 Redis 凭据，只取程序使用的明文密码；
// legacy_password / password_encrypted 为 chart 旧载荷，程序不读取
type kmsRedis struct {
	Password string `json:"password"`
}

// overrideRedisPasswordFromKMS 启用 KMS 时，按 instances 顺序取第一个 password 非空的 Redis 实例覆盖 *password；
// 未启用时不做任何处理，实例都找不到时保留原值
func overrideRedisPasswordFromKMS(instances []string, password *string) error {
	if !kms.Enabled() {
		return nil
	}
	cred, _, found, err := kms.Lookup(kmsKindRedis,
		func(c kmsRedis) bool { return c.Password != "" }, instances...)
	if err != nil {
		return fmt.Errorf("override redis password from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance with password found in %v, keep configured redis password",
			kmsKindRedis, instances)
		return nil
	}
	*password = cred.Password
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
