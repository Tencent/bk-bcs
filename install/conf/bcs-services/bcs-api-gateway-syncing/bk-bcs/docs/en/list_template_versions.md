### Description

List template file versions

### Method and Path

`GET /clusterresources/v1/projects/{project_code}/template/{template_id}/versions`

### Authentication

Both the app and the user are verified. Personal access tokens are supported.

### Request Parameters

| Name | In | Type | Required | Description |
| --- | --- | --- | --- | --- |
| project_code | path | string | Yes | Project code |
| template_id | path | string | Yes | Template file metadata ID |

### Request Example

```sh
curl -X GET 'http://bkapi.example.com/api/bk-bcs/prod/clusterresources/v1/projects/{project_code}/template/{template_id}/versions' \
  -H 'X-Bkapi-Authorization: {"bk_app_code": "xxx", "bk_app_secret": "***", "bk_ticket": "***"}'
```

### Response Example

```json
{
  "code": 0,
  "message": "OK",
  "requestID": "c726c81c-b369-48b0-9647-598cc4f4c490",
  "data": [
    {
      "content": "---\napiVersion: apps/v1 # apiVersion is related to the cluster version(e.g extensions/v1beta1 in 1.8)\nkind: Deployment\nmetadata:\n  name: nginx-deployment\n  labels:\n    app: nginx\nspec:\n  replicas: 2\n  selector:\n    matchLabels:\n      app: nginx\n  template:\n    metadata:\n      labels:\n        app: nginx\n    spec:\n      containers:\n      - name: nginx\n        image: nginx:1.7.9 # replace with image url of BCS dept\n        ports:\n        - containerPort: 80\n---\napiVersion: apps/v1 # apiVersion is related to the cluster version(e.g extensions/v1beta1 in 1.8)\nkind: Deployment\nmetadata:\n  name: nginx-deployment2\n  labels:\n    app: nginx\nspec:\n  replicas: 2\n  selector:\n    matchLabels:\n      app: nginx\n  template:\n    metadata:\n      labels:\n        app: nginx\n    spec:\n      containers:\n      - name: nginx\n        image: nginx:1.7.9 # replace with image url of BCS dept\n        ports:\n        - containerPort: 80\n---\napiVersion: apps/v1 # apiVersion is related to the cluster version(e.g extensions/v1beta1 in 1.8)\nkind: Deployment\nmetadata:\n  name: nginx-deployment3\n  labels:\n    app: nginx\nspec:\n  replicas: 2\n  selector:\n    matchLabels:\n      app: nginx\n  template:\n    metadata:\n      labels:\n        app: nginx\n    spec:\n      containers:\n      - name: nginx\n        image: nginx:1.7.9 # replace with image url of BCS dept\n        ports:\n        - containerPort: 80",
      "createAt": 1717501308,
      "creator": "xxxx",
      "description": "",
      "draft": false,
      "editFormat": "yaml",
      "id": "xxxx",
      "latest": true,
      "projectCode": "testprojectli",
      "templateName": "deployment-1.yaml",
      "templateSpace": "test_multi",
      "version": "v1"
    }
  ],
  "webAnnotations": null
}
```
