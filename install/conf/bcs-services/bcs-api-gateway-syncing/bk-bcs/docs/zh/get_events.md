### 描述

查询集群事件

### 请求方法与路径

`GET /clusterresources/api/v1/projects/{project_code}/clusters/{cluster_id}/events`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| project_code | path | string | 是 | 项目英文名 |
| cluster_id | path | string | 是 | 集群 ID |
| env | query | string | 否 | 事件环境，K8S 集群为 k8s |
| kind | query | string | 否 | 资源类型过滤，如 Pod、Deployment，多个以英文逗号分隔 |
| level | query | string | 否 | 事件级别过滤，如 Normal、Warning，多个以英文逗号分隔 |
| component | query | string | 否 | 事件来源组件过滤，多个以英文逗号分隔 |
| type | query | string | 否 | 事件类型过滤，多个以英文逗号分隔 |
| extraInfo.namespace | query | string | 否 | 命名空间过滤，多个以英文逗号分隔；共享集群需指定 |
| extraInfo.name | query | string | 否 | 资源名称过滤，多个以英文逗号分隔 |
| extraInfo.kind | query | string | 否 | 资源类型过滤（extraInfo 中的 kind），多个以英文逗号分隔 |
| timeBegin | query | integer | 否 | 开始时间，Unix 秒级时间戳 |
| timeEnd | query | integer | 否 | 结束时间，Unix 秒级时间戳 |
| offset | query | integer | 否 | 分页偏移量 |
| length | query | integer | 否 | 返回记录数量上限 |
| field | query | string | 否 | 返回字段，多个以英文逗号分隔，不传返回全部字段 |

### 调用示例

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/api/v1/projects/{project_code}/clusters/{cluster_id}/events' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### 响应示例

```json
{
    "result": true,
    "code": 0,
    "message": "success",
    "data": [
        {
            "env": "k8s",
            "kind": "Pod",
            "level": "Warning",
            "component": "kubelet",
            "type": "BackOff",
            "describe": "Back-off restarting failed container",
            "clusterId": "BCS-K8S-00000",
            "eventTime": "2026-01-01T00:00:00Z",
            "extraInfo": {
                "name": "nginx-7d9c6b5f4-abcde",
                "namespace": "default",
                "kind": "Pod"
            }
        }
    ],
    "total": 1
}
```
