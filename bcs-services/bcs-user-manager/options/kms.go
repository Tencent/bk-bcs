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
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/Tencent/bk-bcs/bcs-common/common/kms"
	"github.com/go-sql-driver/mysql"
)

// kmsKindBkApp KMS 中蓝鲸应用身份凭据类型
const kmsKindBkApp = "bkapp_id_secret"

// kmsBkApp KMS 中的蓝鲸应用身份凭据，只取需要覆盖的 app_secret
type kmsBkApp struct {
	AppSecret string `json:"app_secret"`
}

// OverrideAppSecretFromKMS 启用 KMS 时，按 instances 顺序取第一个 app_secret 非空的实例，覆盖 secrets 指向的全部字段；
// 未启用时不做任何处理，实例都找不到时保留原值。
// 调用时日志组件可能尚未初始化，告警使用标准库 log 输出，且不含凭据值。
func OverrideAppSecretFromKMS(instances []string, secrets ...*string) error {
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

// KMS 中 bcs-user-manager 各组件的实例优先级，与 chart 中原有取值优先级一致
var (
	// KMSInstancesIAM iam_config：global.bkAPP 优先，回退 iamConfig
	KMSInstancesIAM = []string{"default", "user_manager_iam"}
	// KMSInstancesCmdb cmdb：cmdb.bcsCmdb*
	KMSInstancesCmdb = []string{"user_manager_cmdb"}
	// KMSInstancesTokenNotify token_notify.esb_config：tokenNotify.esb*
	KMSInstancesTokenNotify = []string{"token_notify"}
)

// OverrideBCSTokensFromKMS 启用 KMS 时覆盖 BCS 接口 token，实例优先级与 chart 一致：
//   - bootstrap_users 中 admin 用户的 token：env.BK_BCS_adminToken 优先，回退 global 网关 token；
//   - bcs_api.token：env.BK_BCS_gatewayToken 优先，回退 global 网关 token
func OverrideBCSTokensFromKMS(op *UserManagerOptions) error {
	var adminTokens []*string
	for i := range op.BootStrapUsers {
		if op.BootStrapUsers[i].UserType == "admin" {
			adminTokens = append(adminTokens, &op.BootStrapUsers[i].Token)
		}
	}
	if len(adminTokens) > 0 {
		if err := overrideBCSTokenFromKMS([]string{"user_manager_admin", kmsInstanceGateway},
			adminTokens...); err != nil {
			return err
		}
	}
	return overrideBCSTokenFromKMS([]string{"user_manager_gateway", kmsInstanceGateway}, &op.BcsAPI.Token)
}

// kmsKindMySQL KMS 中 MySQL 凭据类型
const kmsKindMySQL = "mysql"

// kmsInstancesMySQL mysql_dsn 对应的实例，与 chart 中 storage.mysql.* / env.BK_BCS_coreDatabaseDsn 对应
var kmsInstancesMySQL = []string{"user_manager"}

// kmsMySQL KMS 中的 MySQL 凭据，只取程序使用的字段；
// root_password / replication_password 只供内置 MySQL 使用，程序不读取
type kmsMySQL struct {
	Username string `json:"username"`
	Password string `json:"password"`
	DSN      string `json:"dsn"`
}

// OverrideMySQLDSNFromKMS 启用 KMS 时用 KMS 中的 MySQL 凭据覆盖 *dsn，须在 DES 解密之后调用（KMS 中为明文）：
//   - 实例中 dsn 非空时整体替换；
//   - 否则把非空的 username / password 写入原 DSN，地址、库名和参数保持不变。
//
// 未启用时不做任何处理，实例找不到时保留原值。错误信息不含 DSN 内容。
func OverrideMySQLDSNFromKMS(dsn *string) error {
	if !kms.Enabled() {
		return nil
	}
	cred, _, found, err := kms.Lookup(kmsKindMySQL, func(c kmsMySQL) bool {
		return c.DSN != "" || c.Username != "" || c.Password != ""
	}, kmsInstancesMySQL...)
	if err != nil {
		return fmt.Errorf("override mysql dsn from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance found in %v, keep configured mysql dsn", kmsKindMySQL, kmsInstancesMySQL)
		return nil
	}
	if cred.DSN != "" {
		*dsn = cred.DSN
		return nil
	}

	cfg, err := mysql.ParseDSN(*dsn)
	if err != nil {
		// ParseDSN 的错误可能带出 DSN 片段，不透传
		return fmt.Errorf("override mysql dsn from kms failed: configured mysql dsn is invalid")
	}
	if cred.Username != "" {
		cfg.User = cred.Username
	}
	if cred.Password != "" {
		cfg.Passwd = cred.Password
	}
	*dsn = cfg.FormatDSN()
	return nil
}

// kmsKindRedis KMS 中 Redis 凭据类型
const kmsKindRedis = "redis"

// kmsInstancesRedis redis_dsn / redis_config 对应的实例，与 chart 中 storage.redis.* / env.BK_BCS_redisDsn 对应
var kmsInstancesRedis = []string{"user_manager"}

// kmsRedis KMS 中的 Redis 凭据，只取程序使用的明文字段；
// legacy_password / password_encrypted 为 chart 旧载荷，程序不读取
type kmsRedis struct {
	Password string `json:"password"`
	DSN      string `json:"dsn"`
}

// OverrideRedisFromKMS 启用 KMS 时用 KMS 中的 Redis 凭据覆盖 *dsn 与 *password，须在 DES 解密之后调用（KMS 中为明文）：
//   - 实例中 dsn 非空时整体替换 *dsn；
//   - 否则 password 非空时写入 *password（redis_config 使用），*dsn 非空时同时替换其中的密码。
//
// 未启用时不做任何处理，实例找不到时保留原值。错误信息不含 DSN 内容。
func OverrideRedisFromKMS(dsn, password *string) error {
	if !kms.Enabled() {
		return nil
	}
	cred, _, found, err := kms.Lookup(kmsKindRedis,
		func(c kmsRedis) bool { return c.DSN != "" || c.Password != "" }, kmsInstancesRedis...)
	if err != nil {
		return fmt.Errorf("override redis from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance found in %v, keep configured redis dsn/password", kmsKindRedis, kmsInstancesRedis)
		return nil
	}
	if cred.DSN != "" {
		*dsn = cred.DSN
		return nil
	}
	*password = cred.Password
	if *dsn == "" {
		return nil
	}
	newDSN, err := replaceRedisDSNPassword(*dsn, cred.Password)
	if err != nil {
		return err
	}
	*dsn = newDSN
	return nil
}

// replaceRedisDSNPassword 把 redis DSN（redis://[user]:[password]@host:port/db）中的密码换成 password（做 URL 转义），
// 其余部分原样保留；DSN 中没有认证信息时补上 ":<password>@"。
// chart 拼出的 DSN 不做转义，不能用 url.Parse 解析，这里按 "://" 与最后一个 "@" 切分；错误信息不含 DSN 内容。
func replaceRedisDSNPassword(dsn, password string) (string, error) {
	schemeEnd := strings.Index(dsn, "://")
	if schemeEnd < 0 {
		return "", fmt.Errorf("override redis from kms failed: configured redis dsn is invalid")
	}
	rest := dsn[schemeEnd+3:]
	escaped := strings.TrimPrefix(url.UserPassword("", password).String(), ":")
	at := strings.LastIndex(rest, "@")
	if at < 0 {
		return dsn[:schemeEnd+3] + ":" + escaped + "@" + rest, nil
	}
	user, _, _ := strings.Cut(rest[:at], ":")
	return dsn[:schemeEnd+3] + user + ":" + escaped + rest[at:], nil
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
