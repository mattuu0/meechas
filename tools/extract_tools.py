#!/usr/bin/env python3
import argparse
import json
import re
import sys
from pathlib import Path

LINE_RE = re.compile(r"^(?P<service>\S+)\s*\|\s*(?P<ts>\S+)\s+(?P<body>.*)$")
NGINX_LEVEL_RE = re.compile(r"\[(error|crit|alert|emerg)\]")
ERROR_KEYWORD_RE = re.compile(r"\b(error|err|failed|panic|fatal|timeout|refused)\b", re.IGNORECASE)
STATUS_5XX_RE = re.compile(r"\b50[0-9]\b")


def extract_json_object(text: str) -> dict | None:
    start = text.find("{")
    if start == -1:
        return None
    try:
        obj = json.loads(text[start:])
        return obj if isinstance(obj, dict) else None
    except json.JSONDecodeError:
        return {"_malformed_json": True}


def is_error_line(service: str, body: str) -> tuple[bool, str]:
    json_obj = extract_json_object(body)
    if json_obj is not None:
        if json_obj.get("_malformed_json"):
            return True, "malformed_json"

        status = json_obj.get("status")
        if isinstance(status, (int, float)) and int(status) >= 400:
            return True, f"http_{int(status)}"
        if isinstance(status, str) and status.isdigit() and int(status) >= 400:
            return True, f"http_{int(status)}"

        err_val = json_obj.get("error")
        if isinstance(err_val, str) and err_val.strip():
            return True, "json_error"
        if isinstance(err_val, dict) and err_val:
            return True, "json_error"

        return False, ""

    if service.startswith("gateway") and NGINX_LEVEL_RE.search(body):
        m = NGINX_LEVEL_RE.search(body)
        return True, f"nginx_{m.group(1)}"

    if ERROR_KEYWORD_RE.search(body) or STATUS_5XX_RE.search(body):
        return True, "keyword_or_5xx"

    return False, ""


def main() -> int:
    parser = argparse.ArgumentParser(description="Docker Compose ログからエラー行を抽出します。")
    parser.add_argument("logfile", nargs="?", help="入力ログファイル（省略時は標準入力）")
    parser.add_argument("-o", "--output", help="出力ファイル（省略時は標準出力）")
    parser.add_argument("--summary", action="store_true", help="種別ごとの件数サマリーを標準エラー出力に表示")
    args = parser.parse_args()

    in_stream = Path(args.logfile).open("r", encoding="utf-8", errors="replace") if args.logfile else sys.stdin
    out_stream = Path(args.output).open("w", encoding="utf-8") if args.output else sys.stdout

    counts: dict[str, int] = {}
    total_lines = 0
    matched_lines = 0

    try:
        for raw_line in in_stream:
            total_lines += 1
            line = raw_line.rstrip("\r\n")
            m = LINE_RE.match(line)
            if m:
                service = m.group("service")
                body = m.group("body")
            else:
                service = "unknown"
                body = line

            matched, reason = is_error_line(service, body)
            if matched:
                matched_lines += 1
                counts[reason] = counts.get(reason, 0) + 1
                out_stream.write(line + "\n")
    finally:
        if args.logfile:
            in_stream.close()
        if args.output:
            out_stream.close()

    if args.summary:
        print(f"checked={total_lines} errors={matched_lines} breakdown={counts}", file=sys.stderr)

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
