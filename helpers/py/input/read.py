from pathlib import Path


def read(name: str | Path) -> list[str]:
    """Read a text file as lines, removing only the line ending."""
    with Path(name).open(encoding="utf-8") as file:
        return [line.rstrip("\r\n") for line in file]
