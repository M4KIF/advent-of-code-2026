from pathlib import Path

from input import read

def test_file_loading_2d_maze():
    lines = read(Path(__file__).with_name("2d_maze.txt"))
    assert len(lines) != 0
