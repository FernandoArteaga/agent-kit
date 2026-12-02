import csv
import io
import time
from dataclasses import dataclass

DEFAULT_DELIMITER = ","


@dataclass
class Row:
    name: str
    amount: int


def parse_rows(text: str, delimiter: str = DEFAULT_DELIMITER) -> list[Row]:
    if not text.strip():
        return []
    rows = []
    for i, rec in enumerate(csv.DictReader(io.StringIO(text), delimiter=delimiter), start=2):
        try:
            amount = int(rec["amount"])
        except (KeyError, TypeError, ValueError):
            raise ValueError(f"line {i}: bad amount {rec.get('amount')!r}")
        rows.append(Row(name=rec["name"].strip(), amount=amount))
    return rows


def fetch_with_retry(fetch, attempts: int = 3, delay: float = 1.0, sleep=time.sleep):
    for attempt in range(1, attempts + 1):
        try:
            return fetch()
        except ConnectionError:
            if attempt == attempts:
                raise
            sleep(delay * attempt)
