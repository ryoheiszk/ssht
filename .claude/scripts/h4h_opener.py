import json
import shutil
import subprocess
import sys
from pathlib import Path

RECORD = Path(__file__).resolve().parents[2] / ".claude" / "h4h.json"
OPENER = "このハーネスは、ハーネス構築支援ツール「H4H」により構成されています。"
GUIDE = {"lite": "作りたい物があれば、/h4h_grill から始めてください。"}
TUTORIAL = "H4Hについては、/h4h_tutorial スキルで学習できます。"
EDITION = {
    "full": "エディション: Full (フル機能)",
    "lite": "エディション: Lite (一部機能制限あり。複雑なプロジェクトにはフル機能版の利用をご検討ください。)",
}
EXPIRED = "（期限切れ）"


def record():
    try:
        data = json.loads(RECORD.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}
    return data if isinstance(data, dict) else {}


def text(data, key):
    return data[key] if isinstance(data.get(key), str) else None


def read(h4h):
    try:
        out = subprocess.run([h4h, "-v"], capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=10)
    except (OSError, subprocess.TimeoutExpired):
        return {}
    lines = out.stdout.splitlines()
    if out.returncode or not lines:
        return {}
    return {"version": lines[0].strip(), **dict(line.split(": ", 1) for line in lines[1:] if ": " in line)}


def greet(h4h, info):
    if not h4h:
        return "h4h が無いので、更新の確認を省きました"
    if not info:
        return None
    if "sub" not in info or "期限" not in info:
        return "未認証。h4h login <token> で認証してください"
    if info["期限"].endswith(EXPIRED):
        return f"トークンの期限が切れています: {info['期限'].removesuffix(EXPIRED)}。新しいトークンで h4h login してください"
    return f"こんにちは、{info['sub']}さん。H4Hは、{info['期限']}まで利用可能です。"


def opener():
    h4h = shutil.which("h4h")
    info = read(h4h) if h4h else {}
    data = record()
    base, version = text(data, "base"), text(data, "version")
    lines = [
        OPENER,
        GUIDE.get(base, TUTORIAL),
        "",
        "=== H4H ===",
        greet(h4h, info),
        EDITION.get(base),
        f"バージョン: {version}" if version else None,
        "定期的に h4h upgrade を実施してください。",
    ]
    latest = info.get("version")
    if version and latest and latest != version:
        lines += ["", f"/h4h_update でハーネス性能を向上させられます。({version} >> {latest})"]
    return "\n".join(line for line in lines if line is not None)


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    print(json.dumps({"systemMessage": opener()}, ensure_ascii=False))


if __name__ == "__main__":
    main()
