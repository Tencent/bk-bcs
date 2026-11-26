"""Shared helpers for offline gateway configuration tests."""

from pathlib import Path

import yaml
from django.template import Context, Engine


ROOT = Path(__file__).resolve().parents[1]
HTTP_METHODS = {"get", "post", "put", "patch", "delete", "head", "options", "trace"}


class UniqueKeyLoader(yaml.SafeLoader):
    """Do not silently discard duplicate YAML mapping keys."""

    def construct_mapping(self, node, deep=False):
        keys = [self.construct_object(key, deep=deep) for key, _ in node.value]
        if len(keys) != len(set(keys)):
            raise ValueError("duplicate YAML mapping key")
        return super().construct_mapping(node, deep=deep)


def load_yaml(text):
    return yaml.load(text, Loader=UniqueKeyLoader)


def load_operations(gateway):
    resources = load_yaml((gateway / "resources.yaml").read_text())
    operations = [
        (path, method, operation)
        for path, methods in resources["paths"].items()
        for method, operation in methods.items()
        if method in HTTP_METHODS
    ]
    return resources, operations


def render_definition(gateway, apps=(), managers=(), gateways=(), environ=None):
    template = Engine().from_string((gateway / "definition.yaml").read_text())
    return load_yaml(template.render(Context({
        "environ": {
            "BKAPI_RELEASE_VERSION": "test-mcp-1",
            "BKAPI_RELEASE_COMMENT": "offline validation",
            "BKAPI_DESCRIPTION": "BCS",
            "BKAPI_STAGE_HOST": "http://bcs-app.svc",
            **(environ or {}),
        },
        "settings": {
            "BK_APP_CODE": "bcs",
            "BK_APIGW_MANAGERS": list(managers),
            "BK_API_GRANT_PERMISSIONS_APPS": list(apps),
            "BK_API_APPLY_PERMISSIONS_GATEWAYS": list(gateways),
            "BK_APIGW_RESOURCE_DOCS_BASE_DIR": "/data/docs",
        },
    }, autoescape=False, use_l10n=False)))


def resolve(resources, value):
    """Inline local $ref references; raises KeyError for dangling references."""
    if isinstance(value, dict):
        if "$ref" in value:
            if not value["$ref"].startswith("#/components/"):
                raise ValueError("non-local reference %s" % value["$ref"])
            target = resources
            for key in value["$ref"][2:].split("/"):
                target = target[key]
            return resolve(resources, target)
        return {key: resolve(resources, item) for key, item in value.items()}
    if isinstance(value, list):
        return [resolve(resources, item) for item in value]
    return value
