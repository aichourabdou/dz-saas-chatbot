"""Temporary stub. Replace this with the real chat logic."""
import json
import sys


def main() -> None:
    data = json.load(sys.stdin)
    message = data.get("message", "")
    print(json.dumps({"reply": f"وصلتني رسالتك: {message}"}, ensure_ascii=False))


if __name__ == "__main__":
    main()
