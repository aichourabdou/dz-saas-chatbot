"""Normal chatbot: read a message and history from stdin, write a JSON reply."""
from __future__ import annotations

import json
import sys

import llm

SYSTEM = (
    "أنت مساعد ذكي ودود. أجب بالدارجة الجزائرية البسيطة وباختصار وبأدب. "
    "إذا ما عرفتش الجواب، قولها بصراحة."
)


def main() -> None:
    try:
        data = json.load(sys.stdin)
    except Exception as exc:
        print(json.dumps({"error": f"invalid input: {exc}"}, ensure_ascii=False))
        return

    message = data.get("message", "")
    if not message:
        print(json.dumps({"error": "message is required"}, ensure_ascii=False))
        return

    history: list[dict[str, str]] = []
    for item in data.get("history", []):
        if isinstance(item, dict) and item.get("role") in ("user", "assistant"):
            history.append(
                {"role": item["role"], "content": str(item.get("content", ""))}
            )

    history.append({"role": "user", "content": str(message)})
    model = data.get("model") or llm.DEFAULT_MODEL

    try:
        reply = llm.complete(SYSTEM, history, model=model)
    except Exception as exc:
        print(json.dumps({"error": str(exc)}, ensure_ascii=False))
        return

    print(json.dumps({"reply": reply}, ensure_ascii=False))


if __name__ == "__main__":
    main()
