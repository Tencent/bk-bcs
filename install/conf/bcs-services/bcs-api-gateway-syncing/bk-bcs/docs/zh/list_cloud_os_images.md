### 描述

根据云厂商、地域、云账号和镜像提供方等筛选条件查询节点可用的操作系统镜像列表。 适用于创建集群、扩容节点或配置节点模板前选择可用节点镜像的场景。 需要提供 cloudID 路径参数，可选填 region、accountID、provider、projectID、clusterID 等过滤条件。 返回镜像列表，包含镜像 ID、别名、CPU 架构、操作系统名称、状态和关联集群信息。

### 请求方法与路径

`GET /clustermanager/v1/clouds/{cloudID}/osimage`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| cloudID | path | string | 是 | 云厂商模板 ID，如 tencentCloud |
| region | query | string | 否 | 云地域信息 |
| accountID | query | string | 否 | 云凭证ID |
| provider | query | string | 否 | 镜像提供方，可选值：PUBLIC_IMAGE、PRIVATE_IMAGE、SHARED_IMAGE、MARKET_IMAGE、CLUSTER_IMAGE、ALL |
| projectID | query | string | 否 | 容器平台项目ID，用于查询使用某个镜像的集群信息列表 |
| clusterID | query | string | 否 | 集群ID，集群正在使用的镜像会添加额外信息 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/osimage' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
