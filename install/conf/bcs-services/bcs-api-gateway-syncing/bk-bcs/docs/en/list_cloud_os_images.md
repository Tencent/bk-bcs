### Description

Query the OS images available for nodes, filtered by cloud provider, region, cloud account, image provider, and so on. Suitable for choosing a node image before creating a cluster, scaling up nodes, or configuring a node template. The cloudID path parameter is required; filter conditions such as region, accountID, provider, projectID, and clusterID are optional. Returns the list of images, including image ID, alias, CPU architecture, OS name, status, and associated clusters.

### Method and Path

`GET /clustermanager/v1/clouds/{cloudID}/osimage`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| cloudID | path | string | Yes | Cloud provider template ID, such as tencentCloud |
| region | query | string | No | Cloud region information |
| accountID | query | string | No | Cloud credential ID |
| provider | query | string | No | Image provider, valid values: PUBLIC_IMAGE, PRIVATE_IMAGE, SHARED_IMAGE, MARKET_IMAGE, CLUSTER_IMAGE, ALL |
| projectID | query | string | No | Container Service project ID, used to query the list of clusters that use an image |
| clusterID | query | string | No | Cluster ID; additional information is added for images in use by the cluster |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/clouds/{cloudID}/osimage' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```
