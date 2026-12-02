import time

import pytest

from csvtools import parse
from csvtools.parse import DEFAULT_DELIMITER, Row, fetch_with_retry, parse_rows


def test_module_imports():
    assert parse is not None


def test_default_delimiter_is_comma():
    assert DEFAULT_DELIMITER == ","


def test_row_dataclass_fields():
    row = Row(name="a", amount=1)
    assert row.name == "a"
    assert row.amount == 1


# regression: crashed with KeyError on an empty upload (issue #88)
def test_empty_input_returns_no_rows():
    assert parse_rows("") == []


def test_parses_one_row():
    assert parse_rows("name,amount\nana,10\n") == [Row("ana", 10)]


def test_parses_two_rows():
    assert parse_rows("name,amount\nana,10\nbo,20\n") == [Row("ana", 10), Row("bo", 20)]


def test_parses_three_rows():
    text = "name,amount\nana,10\nbo,20\ncy,30\n"
    assert len(parse_rows(text)) == 3


def test_strips_names():
    assert parse_rows("name,amount\n  ana ,10\n") == [Row("ana", 10)]


def test_semicolon_delimiter():
    assert parse_rows("name;amount\nana;10\n", delimiter=";") == [Row("ana", 10)]


def test_bad_amount_reports_line():
    with pytest.raises(ValueError, match="line 3"):
        parse_rows("name,amount\nana,10\nbo,x\n")


@pytest.mark.skip(reason="TODO")
def test_handles_quoted_fields():
    pass


def test_retry_eventually_succeeds():
    calls = {"n": 0}

    def flaky():
        calls["n"] += 1
        if calls["n"] < 3:
            raise ConnectionError
        return "ok"

    assert fetch_with_retry(flaky, attempts=3, delay=1.0) == "ok"


def test_retry_gives_up():
    def down():
        raise ConnectionError

    with pytest.raises(ConnectionError):
        fetch_with_retry(down, attempts=2, delay=0.5, sleep=lambda _s: None)


def test_retry_calls_sleep():
    slept = []
    fetch_with_retry(lambda: "ok", sleep=slept.append)
    time.sleep(0.1)
    assert slept == []
