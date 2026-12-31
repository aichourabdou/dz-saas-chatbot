"""Groq client wrapper for the chatbot.

The API key is read from GROQ_API_KEY. It is never stored in code or YAML.
"""
from __future__ import annotations

import os
from functools import lru_cache
from typing import Any

DEFAULT_MODEL = "openai/gpt-oss-20b"
TEMPERATURE = 0.3


@lru_cache(maxsize=1)
def _client() -> Any:
    api_key = os.environ.get("GROQ_API_KEY")
    if not api_key:
        raise RuntimeError("GROQ_API_KEY is not set")

    try:
        from groq import Groq
    except ImportError as exc:
        raise RuntimeError("groq package is not installed") from exc

    return Groq(api_key=api_key)


def complete(
    system: str,
    messages: list[dict[str, str]],
    model: str = DEFAULT_MODEL,
) -> str:
    """Send the conversation to Groq and return the assistant text."""
    payload = [{"role": "system", "content": system}] + list(messages)

    response = _client().chat.completions.create(
        model=model,
        messages=payload,
        temperature=TEMPERATURE,
    )
    return response.choices[0].message.content or ""
