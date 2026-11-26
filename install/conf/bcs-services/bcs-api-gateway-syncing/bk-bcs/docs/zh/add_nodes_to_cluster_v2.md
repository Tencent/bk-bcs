### 描述

上架集群节点

指定IP，给集群增加节点(云CVM节点和IDC第三方节点)，会触发相关自动化流程。

### 请求方法与路径

`POST /clustermanager/v2/cluster/{clusterID}/node`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |

### 请求体

| 字段 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- |
| login | object | 否 |  |
| login.keyPair | object | 否 |  |
| login.keyPair.keyID | string | 否 | 密钥ID，必填字段 |
| login.keyPair.keyPublic | string | 否 | key公钥信息(base64存储) |
| login.keyPair.keySecret | string | 否 | key私钥信息(base64存储) |
| login.initLoginPassword | string | 否 | 新实例初始设置password,如果不设置系统自动生成 |
| login.initLoginUsername | string | 否 | 新实例初始设置username |
| nodes | string[] | 是 | 扩容的集群节点IP地址 |
| advance | object | 否 |  |
| advance.nodeOs | string | 否 | 上架节点时可支持设置自定义节点镜像,不设置时复用集群镜像 |
| advance.isGPUNode | boolean | 否 | 是否GPU节点 |
| operator | string | 否 | 操作者 |
| nodeGroupID | string | 否 | 扩容节点如果需要加入NodeGroup，需要填写关联ID |
| isExternalNode | boolean | 否 | 上架第三方节点需置为true, 且必须关联nodeGroupID |
| nodeTemplateID | string | 否 | 关联的节点模板ID |
| onlyCreateInfo | boolean | 否 | 仅写入节点信息，默认是false。仅写入节点信息时，会通过cluster所属cloudprovider查询节点信息，并设置为RUNNING。 |
| initLoginPassword | string | 否 | 重装时的初始密码, 可为空 |

### 调用示例

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v2/cluster/{clusterID}/node' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "nodes": [
    ""
  ]
}'
```
