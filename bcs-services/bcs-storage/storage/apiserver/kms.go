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

package apiserver

import (
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/Tencent/bk-bcs/bcs-common/common/kms"
)

// kmsInstanceStorage bcs-storage 主库及消息队列凭据对应的 KMS 实例
const kmsInstanceStorage = "storage"

// kmsInstancesRabbitMQ 消息队列对应的 KMS 实例，与 chart 中 env.BK_BCS_rabbitmqAddress / storage.messageQueue.* 对应
var kmsInstancesRabbitMQ = []string{kmsInstanceStorage}

// resolveQueueAddress 解析消息队列地址：
//   - 未启用 KMS：按原逻辑解密地址中的密码；
//   - 启用 KMS 且实例中 uri 非空：直接使用 uri（KMS 中为明文，不再解密）；
//   - 否则按原逻辑解密后，再用 KMS 中非空的账号密码替换。
func resolveQueueAddress(address string) (string, error) {
	if !kms.Enabled() {
		return transQueueAddressPwd(address)
	}
	cred, found, err := lookupRabbitMQFromKMS(kmsInstancesRabbitMQ)
	if err != nil {
		return "", err
	}
	if found && cred.URI != "" {
		return cred.URI, nil
	}
	newAddress, err := transQueueAddressPwd(address)
	if err != nil {
		return "", err
	}
	if !found || (cred.Username == "" && cred.Password == "") {
		return newAddress, nil
	}
	return replaceAMQPUserinfo(newAddress, cred.Username, cred.Password)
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

// kmsMongoInstances 返回 storage-database.conf 中某个 mongodb 配置段对应的 KMS 实例：
// mongodb/event 使用 storage.mongodbEvent.*，未配置时与容器启动脚本一致回退主库账号；其余段使用 storage.mongodb.*
func kmsMongoInstances(key string) []string {
	if key == "mongodb/event" {
		return []string{"storage_event", kmsInstanceStorage}
	}
	return []string{kmsInstanceStorage}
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
// KMS 中为明文，调用方须在原有密码解密之后调用。未启用时不做任何处理，实例找不到时保留原值
func overrideMongoFromKMS(instances []string, username, password *string) error {
	if !kms.Enabled() {
		return nil
	}
	cred, _, found, err := kms.Lookup(kmsKindMongoDB,
		func(c kmsMongoDB) bool { return c.Username != "" || c.Password != "" }, instances...)
	if err != nil {
		return fmt.Errorf("override mongodb from kms failed: %w", err)
	}
	if !found {
		log.Printf("kms: no %s instance found in %v, keep configured mongodb username/password",
			kmsKindMongoDB, instances)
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
