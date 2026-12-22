import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "scripts"))

import h4h_scan as scan

WARNING = 100
TOP = 10


def main(args):
    sizes = sorted(((len(text.splitlines()), path) for path, text in scan.texts() if scan.counted(path)), reverse=True)
    big = [(n, path) for n, path in sizes if n > WARNING]
    critical = sum(n > scan.LIMIT for n, _ in big)
    lines = [f"総行数: {sum(n for n, _ in sizes)}", f"critical（{scan.LIMIT} 行超え）: {critical} 件", f"warning（{WARNING} 行超え）: {len(big) - critical} 件"]
    shown = big if "--all" in args else big[:TOP]
    lines += [f"{'critical' if n > scan.LIMIT else 'warning'}: {path} {n} 行" for n, path in shown]
    if len(shown) < len(big):
        lines.append(f"ほか {len(big) - len(shown)} 件。全件は --all")
    print("\n".join(lines))


if __name__ == "__main__":
    main(sys.argv[1:])
