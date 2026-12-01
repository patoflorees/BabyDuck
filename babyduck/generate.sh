#!/usr/bin/env sh
# Regenera el scanner y el parser de Go a partir de grammar/BabyDuck.g4
set -e
cd "$(dirname "$0")"
JAR="tools/antlr-4.13.1-complete.jar"
if [ ! -f "$JAR" ]; then
  echo "Falta $JAR — descárgalo de https://www.antlr.org/download" >&2
  exit 1
fi
java -jar "$JAR" \
  -Dlanguage=Go \
  -package parser \
  -listener -no-visitor \
  -Xexact-output-dir -o parser \
  grammar/BabyDuck.g4
echo "Parser generado en ./parser"
