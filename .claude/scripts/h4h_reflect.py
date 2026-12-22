import json
import sys
from pathlib import Path

RECORD = Path(__file__).resolve().parents[2] / ".claude" / "h4h.json"
MARK = "ハーネス自己改良:"
HEAD = "直前の AI の質問・提案・決めたこと・済ませた動作に、ユーザーが異論・訂正・疑問を返していたら、ハーネスの改善点の可能性がある。"
TAIL = f"応答の最後の行は「{MARK} 不要」か「{MARK} あり。<一言>（/h4h_reflect）」"
FULL = "目の前を直して終わりにせず、確認せず /h4h_reflect で backlog に入れる。"
LITE = "明らかに改善したほうがよいものだけ、/h4h_reflect で改善案を示す。細かすぎる改善は扱わない。"


def base():
    try:
        data = json.loads(RECORD.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return None
    return data.get("base") if isinstance(data, dict) else None


def nudge():
    return HEAD + (LITE if base() == "lite" else FULL) + TAIL


def last(data):
    if "last_assistant_message" in data:
        return data["last_assistant_message"]
    try:
        rows = Path(data["transcript_path"]).read_text(encoding="utf-8").splitlines()
    except (KeyError, OSError):
        return None
    for row in reversed(rows):
        entry = json.loads(row)
        if entry.get("type") == "assistant":
            texts = [c["text"] for c in entry["message"]["content"] if c.get("type") == "text"]
            if texts:
                return "\n".join(texts)
    return None


def missing(data):
    text = last(data)
    if text is None or data.get("stop_hook_active"):
        return False
    return not any(line.strip().startswith(MARK) for line in text.splitlines())


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    data = json.loads(sys.stdin.buffer.read().decode("utf-8"))
    event = data.get("hook_event_name")
    if event == "UserPromptSubmit":
        body = {"hookSpecificOutput": {"hookEventName": event, "additionalContext": nudge()}}
    elif event == "Stop" and missing(data):
        body = {"decision": "block", "reason": f"応答の最後に「{MARK}」の行を足す\n{nudge()}"}
    else:
        return
    print(json.dumps(body, ensure_ascii=False))


if __name__ == "__main__":
    main()
