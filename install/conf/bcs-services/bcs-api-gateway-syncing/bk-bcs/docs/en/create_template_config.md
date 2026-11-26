### Description

Create a template configuration

Create a new template configuration; the complete configuration must be provided.

### Method and Path

`POST /clustermanager/v1/templateconfigs`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

None

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| provider | string | Yes | Cloud provider type, such as aws/azure/gcp |
| clusterID | string | No | Cluster ID |
| projectID | string | Yes | Unique BCS project identifier, a 32-character hexadecimal string (such as an MD5). Difference from projectCode: projectID is the internal API identifier, while projectCode is the human-readable project code. |
| businessID | string | Yes | Business ID |
| configType | string | Yes | Template configuration type, such as cloud/cluster/nodegroup |
| cloudTemplateConfig | object | No | Configuration of the cloud template |
| cloudTemplateConfig.taskTimeTemplateConfig | object | No | Task time configuration |
| cloudTemplateConfig.taskTimeTemplateConfig.timeoutConfig | object[] | No | Timeout configuration of task steps |
| cloudTemplateConfig.taskTimeTemplateConfig.timeoutConfig[].timeout | integer | No | Timeout, in minutes |
| cloudTemplateConfig.taskTimeTemplateConfig.timeoutConfig[].stepName | string | No | Step name |
| cloudTemplateConfig.cloudNetworkTemplateConfig | object | No | Network configuration of the cloud template |
| cloudTemplateConfig.cloudNetworkTemplateConfig.cidrSteps | object[] | No | CIDR auto scale-up step (varies with environment variable configuration) |
| cloudTemplateConfig.cloudNetworkTemplateConfig.cidrSteps[].env | string | No |  |
| cloudTemplateConfig.cloudNetworkTemplateConfig.cidrSteps[].step | integer | No |  |
| cloudTemplateConfig.cloudNetworkTemplateConfig.serviceSteps | integer[] | No | Scale-up step for the number of services |
| cloudTemplateConfig.cloudNetworkTemplateConfig.perNodePodNum | integer[] | No | Number of pods per node |
| cloudTemplateConfig.cloudNetworkTemplateConfig.underlaySteps | integer[] | No | Step for subnets allocated manually by users in underlay network mode |
| cloudTemplateConfig.cloudNetworkTemplateConfig.underlayAutoSteps | integer[] | No | Step for subnets allocated automatically in underlay network mode |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clustermanager/v1/templateconfigs' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "businessID": "",
  "projectID": "",
  "provider": "",
  "configType": ""
}'
```
