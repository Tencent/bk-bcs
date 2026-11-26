"""Generate zh/en resource docs of the bk-bcs gateway from bk-bcs/resources.yaml.

English text comes from tools/bk_bcs_docs_en.yaml (Chinese text -> English text).

    python tools/gen_bk_bcs_docs.py            # write bk-bcs/docs/{zh,en}/*.md
    python tools/gen_bk_bcs_docs.py --check    # exit 1 if docs are missing or out of date
    python tools/gen_bk_bcs_docs.py --extract  # print Chinese text without English translation as JSON
"""

import argparse
import json
import re
import sys
from pathlib import Path

import yaml


ROOT = Path(__file__).resolve().parents[1]
RESOURCES = ROOT / "bk-bcs" / "resources.yaml"
DOCS = ROOT / "bk-bcs" / "docs"
LEGACY_DOCS = ROOT / "bcs-api-gateway" / "docs" / "zh"
TRANSLATIONS = Path(__file__).resolve().parent / "bk_bcs_docs_en.yaml"
HTTP_METHODS = ("get", "post", "put", "patch", "delete")
LANGUAGES = ("zh", "en")
SYSTEM_PREFIX = "system_"
BASE_URL = "http://bkapi.example.com/api/bk-bcs/prod"
MAX_DEPTH = 8
CJK = re.compile(r"[\u4e00-\u9fff]")

LABELS = {
    "zh": {
        "description": "描述",
        "request": "请求方法与路径",
        "auth": "认证",
        "auth_user": "需要认证应用和用户，支持使用个人令牌访问。",
        "auth_system": "只认证应用，不认证用户。",
        "parameters": "请求参数",
        "parameter_header": "| 参数名称 | 参数位置 | 类型 | 必选 | 描述 |",
        "body": "请求体",
        "body_header": "| 字段 | 类型 | 必选 | 描述 |",
        "none": "无",
        "yes": "是",
        "no": "否",
        "enum": "可选值",
        "example": "调用示例",
        "response_example": "响应示例",
    },
    "en": {
        "description": "Description",
        "request": "Method and Path",
        "auth": "Authentication",
        "auth_user": "Both the app and the user are verified. Personal access tokens are supported.",
        "auth_system": "Only the app is verified; the user is not verified.",
        "parameters": "Request Parameters",
        "parameter_header": "| Name | In | Type | Required | Description |",
        "body": "Request Body",
        "body_header": "| Field | Type | Required | Description |",
        "none": "None",
        "yes": "Yes",
        "no": "No",
        "enum": "Allowed values",
        "example": "Request Example",
        "response_example": "Response Example",
    },
}


class Translator:
    def __init__(self, lang, table):
        self.lang = lang
        self.table = table
        self.missing = set()

    def __call__(self, text):
        if self.lang == "zh" or not text or not CJK.search(text):
            return text
        if text not in self.table:
            self.missing.add(text)
            return text
        return self.table[text]


def load_resources():
    resources = yaml.safe_load(RESOURCES.read_text())
    operations = [
        (path, method, operation)
        for path, methods in resources["paths"].items()
        for method, operation in methods.items()
        if method in HTTP_METHODS
    ]
    return resources, operations


def resolve(resources, value):
    while isinstance(value, dict) and "$ref" in value:
        target = resources
        for key in value["$ref"][2:].split("/"):
            target = target[key]
        value = target
    return value


def cell(text):
    return str(text).strip().replace("|", "\\|").replace("\r", "").replace("\n", "<br>")


def schema_type(resources, schema):
    schema = resolve(resources, schema) or {}
    kind = schema.get("type")
    if kind == "array":
        return schema_type(resources, schema.get("items", {})) + "[]"
    if kind == "object" and "properties" not in schema and isinstance(schema.get("additionalProperties"), dict):
        return "map<string, %s>" % schema_type(resources, schema["additionalProperties"])
    return kind or "object"


def schema_description(schema, name, t, labels):
    text = schema.get("description") or ""
    title = schema.get("title") or ""
    if not text and title and title != name and CJK.search(title):
        text = title
    text = t(text)
    if schema.get("enum"):
        values = ", ".join("`%s`" % value for value in schema["enum"])
        text = "%s%s%s: %s" % (text, "<br>" if text else "", labels["enum"], values)
    return text


def body_rows(resources, schema, prefix, t, labels, depth=0):
    schema = resolve(resources, schema) or {}
    if depth > MAX_DEPTH:
        return
    if schema.get("type") == "array":
        yield from body_rows(resources, schema.get("items", {}), prefix + "[]", t, labels, depth + 1)
        return
    if "properties" not in schema and isinstance(schema.get("additionalProperties"), dict):
        value = resolve(resources, schema["additionalProperties"])
        if "properties" in value or value.get("type") == "array":
            yield from body_rows(resources, value, prefix + ".{key}", t, labels, depth + 1)
        return
    required = set(schema.get("required", []))
    for name, prop in schema.get("properties", {}).items():
        prop = resolve(resources, prop)
        field = "%s.%s" % (prefix, name) if prefix else name
        yield "| %s | %s | %s | %s |" % (
            field,
            schema_type(resources, prop),
            labels["yes"] if name in required else labels["no"],
            cell(schema_description(prop, name, t, labels)),
        )
        yield from body_rows(resources, prop, field, t, labels, depth + 1)


def example_value(resources, schema, depth=0):
    schema = resolve(resources, schema) or {}
    if "example" in schema:
        return schema["example"]
    if schema.get("enum"):
        return schema["enum"][0]
    kind = schema.get("type")
    if kind == "array":
        return [example_value(resources, schema.get("items", {}), depth + 1)] if depth < MAX_DEPTH else []
    if kind == "integer" or kind == "number":
        return 0
    if kind == "boolean":
        return False
    if kind == "string":
        return ""
    if depth >= MAX_DEPTH or "properties" not in schema:
        return {}
    required = schema.get("required") or []
    names = required if required else (list(schema["properties"]) if depth == 0 else [])
    return {name: example_value(resources, schema["properties"][name], depth + 1) for name in names}


def legacy_response_example(name):
    legacy = name[len(SYSTEM_PREFIX):] if name.startswith(SYSTEM_PREFIX) else name
    path = LEGACY_DOCS / ("%s.md" % legacy)
    if not path.exists():
        return None
    match = re.search(r"^#+\s*响应示例\s*\n+```(\w*)\n(.*?)\n```", path.read_text(), re.S | re.M)
    return (match.group(1) or "json", match.group(2).rstrip()) if match else None


def render(resources, path, method, operation, t):
    labels = LABELS[t.lang]
    name = operation["operationId"]
    config = operation["x-bk-apigateway-resource"]
    lines = ["### %s" % labels["description"], "", t(operation["description"]).strip(), ""]

    lines += ["### %s" % labels["request"], "", "`%s %s`" % (method.upper(), path), ""]
    auth = labels["auth_user"] if config["authConfig"]["userVerifiedRequired"] else labels["auth_system"]
    lines += ["### %s" % labels["auth"], "", auth, ""]

    parameters = [resolve(resources, p) for p in operation.get("parameters", [])]
    lines += ["### %s" % labels["parameters"], ""]
    if parameters:
        lines += [labels["parameter_header"], "| --- | --- | --- | --- | --- |"]
        for p in parameters:
            schema = resolve(resources, p.get("schema", {}))
            text = t(p.get("description") or "")
            if schema.get("enum"):
                text += "%s%s: %s" % ("<br>" if text else "", labels["enum"],
                                      ", ".join("`%s`" % v for v in schema["enum"]))
            lines.append("| %s | %s | %s | %s | %s |" % (
                p["name"], p["in"], schema_type(resources, schema),
                labels["yes"] if p.get("required") else labels["no"], cell(text)))
    else:
        lines.append(labels["none"])
    lines.append("")

    body = None
    if "requestBody" in operation:
        body = resolve(resources, operation["requestBody"]["content"]["application/json"]["schema"])
        rows = list(body_rows(resources, body, "", t, labels))
        lines += ["### %s" % labels["body"], ""]
        lines += [labels["body_header"], "| --- | --- | --- | --- |", *rows] if rows else [labels["none"]]
        lines.append("")

    credentials = '"bk_app_code": "xxx", "bk_app_secret": "***"'
    if config["authConfig"]["userVerifiedRequired"]:
        credentials += ', "bk_ticket": "***"'
    query = "&".join("%s={%s}" % (p["name"], p["name"]) for p in parameters if p["in"] == "query" and p.get("required"))
    url = BASE_URL + path + ("?" + query if query else "")
    curl = ["curl -X %s '%s'" % (method.upper(), url), "  -H 'X-Bkapi-Authorization: {%s}'" % credentials]
    curl += ["  -H '%s: {%s}'" % (p["name"], p["name"]) for p in parameters if p["in"] == "header" and p.get("required")]
    if body is not None:
        data = json.dumps(example_value(resources, body), ensure_ascii=False, indent=2).replace("'", "'\\''")
        curl += ["  -H 'Content-Type: application/json'", "  -d '%s'" % data]
    lines += ["### %s" % labels["example"], "", "```sh", " \\\n".join(curl), "```", ""]

    example = legacy_response_example(name)
    if example:
        lines += ["### %s" % labels["response_example"], "", "```%s" % example[0], example[1], "```", ""]
    return "\n".join(lines).rstrip() + "\n"


def build(table):
    resources, operations = load_resources()
    docs, missing = {}, set()
    for lang in LANGUAGES:
        t = Translator(lang, table)
        for path, method, operation in operations:
            docs[lang, operation["operationId"]] = render(resources, path, method, operation, t)
        missing |= t.missing
    return docs, missing


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true")
    parser.add_argument("--extract", action="store_true")
    args = parser.parse_args()

    table = yaml.safe_load(TRANSLATIONS.read_text()) if TRANSLATIONS.exists() else {}
    docs, missing = build(table or {})
    if args.extract:
        json.dump(sorted(missing), sys.stdout, ensure_ascii=False, indent=1)
        return 0
    if missing:
        print("missing English translation for %d texts, run with --extract" % len(missing), file=sys.stderr)
        return 1

    expected = {DOCS / lang / ("%s.md" % name): text for (lang, name), text in docs.items()}
    if args.check:
        actual = {p for p in DOCS.glob("*/*.md")}
        stale = sorted(str(p.relative_to(ROOT)) for p, text in expected.items()
                       if not p.exists() or p.read_text() != text)
        extra = sorted(str(p.relative_to(ROOT)) for p in actual - expected.keys())
        for item in stale:
            print("out of date: %s" % item, file=sys.stderr)
        for item in extra:
            print("unexpected: %s" % item, file=sys.stderr)
        return 1 if stale or extra else 0

    for lang in LANGUAGES:
        (DOCS / lang).mkdir(parents=True, exist_ok=True)
        for p in (DOCS / lang).glob("*.md"):
            if p not in expected:
                p.unlink()
    for p, text in expected.items():
        p.write_text(text)
    return 0


if __name__ == "__main__":
    sys.exit(main())
