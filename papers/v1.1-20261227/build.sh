#!/bin/bash
set -euo pipefail
for src in *.tex; do
  for run in 1 2; do
    xelatex -no-shell-escape -halt-on-error -interaction=nonstopmode "$src" > "$src.build"
  done
done
python3 audit.py .
