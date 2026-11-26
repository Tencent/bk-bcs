### Description

Preview template file deployment

### Method and Path

`POST /clusterresources/v1/projects/{project_code}/template/preview`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |

### Request Body

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| templateVersions | string[] | No | List of template file version IDs |
| variables | map<string, string> | No | Template file variable values |
| clusterID | string | Yes | Target cluster ID |
| namespace | string | Yes | Target namespace |
| values | string | No | Values content of the template set |

### Request Example

```sh
curl -X POST 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/preview' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}' \
  -H 'Content-Type: application/json' \
  -d '{
  "clusterID": "",
  "namespace": ""
}'
```

### Response Example

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "39012af3-4b12-476c-baa2-669883ad297e",
  "data": {
    "error": "unknown",
    "items": [
      {
        "content": "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  annotations:\n    io.tencent.paas.creator: xxx\n    io.tencent.paas.source_type: template\n    io.tencent.paas.template_name: test_multi/deployment-1.yaml\n    io.tencent.paas.template_version: v1\n    io.tencent.paas.updator: xxx\n  labels:\n    app: nginx\n  name: nginx-deployment\n  namespace: hito-test\nspec:\n  replicas: 2\n  selector:\n    matchLabels:\n      app: nginx\n  template:\n    metadata:\n      labels:\n        app: nginx\n    spec:\n      containers:\n      - image: nginx:1.7.9\n        name: nginx\n        ports:\n        - containerPort: 80\n",
        "kind": "Deployment",
        "name": "nginx-deployment",
        "previousContent": ""
      },
      {
        "content": "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  annotations:\n    io.tencent.paas.creator: xxx\n    io.tencent.paas.source_type: template\n    io.tencent.paas.template_name: test_multi/deployment-1.yaml\n    io.tencent.paas.template_version: v1\n    io.tencent.paas.updator: xxx\n  labels:\n    app: nginx\n  name: nginx-deployment2\n  namespace: hito-test\nspec:\n  replicas: 2\n  selector:\n    matchLabels:\n      app: nginx\n  template:\n    metadata:\n      labels:\n        app: nginx\n    spec:\n      containers:\n      - image: nginx:1.7.9\n        name: nginx\n        ports:\n        - containerPort: 80\n",
        "kind": "Deployment",
        "name": "nginx-deployment2",
        "previousContent": ""
      },
      {
        "content": "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  annotations:\n    io.tencent.paas.creator: xxx\n    io.tencent.paas.source_type: template\n    io.tencent.paas.template_name: test_multi/deployment-1.yaml\n    io.tencent.paas.template_version: v1\n    io.tencent.paas.updator: xxx\n  labels:\n    app: nginx\n  name: nginx-deployment3\n  namespace: hito-test\nspec:\n  replicas: 2\n  selector:\n    matchLabels:\n      app: nginx\n  template:\n    metadata:\n      labels:\n        app: nginx\n    spec:\n      containers:\n      - image: nginx:1.7.9\n        name: nginx\n        ports:\n        - containerPort: 80\n",
        "kind": "Deployment",
        "name": "nginx-deployment3",
        "previousContent": ""
      }
    ]
  },
  "webAnnotations": null
}
```
