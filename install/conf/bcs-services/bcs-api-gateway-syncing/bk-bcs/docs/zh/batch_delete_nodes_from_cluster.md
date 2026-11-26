### 描述

批量下架集群节点

批量下架集群节点(包括集群手动上下架节点、CA节点、第三方节点等)。

### 请求方法与路径

`DELETE /clustermanager/v1/clusters/{clusterID}/nodes/-/batch`

### 认证

需要认证应用和用户，支持使用个人令牌访问。

### 请求参数

| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |
| --- | --- | --- | --- | --- |
| clusterID | path | string | 是 | 集群 ID |
| nodeIPs | query | string | 否 | nodeIPs. 需要缩容的IP列表,字符','隔开 |
| virtualNodeIDs | query | string | 否 | virtualNodeIDs. 需要缩容的虚拟节点列表,字符','隔开 |
| operator | query | string | 否 | operator. 操作者 |
| deleteMode | query | string | 否 | deleteMode. 删除模式，retain(移除集群节点，但是保留主机)，terminate(只支持按量计费的机器)，默认是RETAIN |

### 调用示例

```sh
curl -X DELETE 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clusters/{clusterID}/nodes/-/batch' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
