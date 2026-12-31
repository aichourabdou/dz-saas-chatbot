"""Load store data from config.yaml and select relevant context.

The config may contain a `policies` string or list and a `products` list.
Missing sections are simply ignored, so the file works before the store data
is added.
"""
from __future__ import annotations

import re
from pathlib import Path
from typing import Any

CONFIG_PATH = Path(__file__).resolve().parent.parent / "config" / "config.yaml"


def load_config(path: Path = CONFIG_PATH) -> dict[str, Any]:
    """Read config.yaml and return it as a dictionary."""
    if not path.exists():
        return {}

    try:
        import yaml
    except ImportError as exc:
        raise RuntimeError("pyyaml package is not installed") from exc

    with path.open(encoding="utf-8") as handle:
        data = yaml.safe_load(handle) or {}

    return data if isinstance(data, dict) else {}


def _product_text(product: Any) -> str:
    if isinstance(product, str):
        return product.strip()
    if isinstance(product, dict):
        return " ".join(str(value) for value in product.values() if value)
    return ""


def _entries(config: dict[str, Any]) -> list[str]:
    """Turn policies and products into a flat list of searchable lines."""
    lines: list[str] = []

    policies = config.get("policies")
    if isinstance(policies, str):
        lines.extend(line.strip() for line in policies.splitlines() if line.strip())
    elif isinstance(policies, list):
        lines.extend(str(item).strip() for item in policies if str(item).strip())

    products = config.get("products")
    if isinstance(products, list):
        lines.extend(text for text in map(_product_text, products) if text)
    elif isinstance(products, dict):
        for name, details in products.items():
            text = f"{name} {_product_text(details)}".strip()
            if text:
                lines.append(text)

    return lines


def relevant_context(
    question: str,
    config: dict[str, Any] | None = None,
    limit: int = 6,
) -> str:
    """Return the config lines most relevant to the question."""
    cfg = load_config() if config is None else config
    lines = _entries(cfg)
    if not lines:
        return ""

    tokens = [
        token for token in re.split(r"\W+", question, flags=re.UNICODE)
        if len(token) >= 2
    ]

    scored: list[tuple[int, str]] = []
    for line in lines:
        score = sum(1 for token in tokens if token in line)
        if score:
            scored.append((score, line))

    scored.sort(key=lambda item: item[0], reverse=True)
    chosen = [line for _, line in scored[:limit]]
    if not chosen:
        chosen = lines[:limit]

    return "\n".join(chosen)
