#!/bin/bash
# Runs one check once through fitness and splits its time between its own process and each git, gh or go call.

# Usage: scripts/profile-check.sh <check> [out-dir]
# Each call's wall time and processor time, user plus system, go to <out-dir>/calls.tsv. Nothing is reused: FITNESS_NO_CACHE is set.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

check="${1:?usage: scripts/profile-check.sh <check> [out-dir]}"
out="${2:-out/profile-check}"
rm -rf "$out"
mkdir -p "$out/bin" "$out/shim" "$out/real"
out="$(cd "$out" && pwd)"
go build -o "$out/real/" ./cmd/...
bundle="$("${FITNESS_INSTALL_DIR:-$HOME/.local/share/fitness}/fitness-install" --version latest --install-only | tail -n 1)"

# seconds turns the times builtin's children line, such as 0m0.380s 0m0.120s, into one sum of seconds.
cat > "$out/seconds.awk" << 'EOF'
function s(t) { split(t, p, /[ms]/); return p[1] * 60 + p[2] }
END { printf "%.3f", s($1) + s($2) }
EOF

# Each shim runs the real tool, then logs the tool, its wall seconds, its processor seconds and its first arguments.
for tool in git gh go; do
  real="$(command -v "$tool")" || continue
  cat > "$out/shim/$tool" << EOF
#!/bin/bash
start=\$(perl -MTime::HiRes=time -e 'printf "%.3f", time')
"$real" "\$@"
code=\$?
end=\$(perl -MTime::HiRes=time -e 'printf "%.3f", time')
times > "$out/times.\$\$"
cpu=\$(tail -n 1 "$out/times.\$\$" | awk -f "$out/seconds.awk")
rm -f "$out/times.\$\$"
printf '%s\t%s\t%s\t%s\n' "$tool" "\$(echo "\$end - \$start" | bc)" "\$cpu" "\${*:0:3}" | cut -c 1-200 >> "$out/calls.tsv"
exit \$code
EOF
  chmod +x "$out/shim/$tool"
done

# The profiled check runs with the shims first on PATH and logs its own processor seconds, children included.
for program in "$out/real"/fitness-check-*; do
  name="$(basename "$program")"
  if [ "$name" = "fitness-check-$check" ]; then
    cat > "$out/bin/$name" << EOF
#!/bin/bash
PATH="$out/shim:\$PATH" "$program" "\$@"
code=\$?
times > "$out/times.txt"
tail -n 1 "$out/times.txt" | awk -f "$out/seconds.awk" > "$out/process.txt"
exit \$code
EOF
    chmod +x "$out/bin/$name"
  else
    ln -s "$program" "$out/bin/$name"
  fi
done
: > "$out/calls.tsv"
NO_COLOR=1 FITNESS_NO_CACHE=1 GOFLAGS=-count=1 FITNESS_CHECKS_DIR="$out/bin" "$bundle/fitness" "$check" > "$out/run.txt" 2>&1 || true

printf 'runner\t%s\n' "$(grep -o '· [0-9]*ms$' "$out/run.txt" | tr -dc '0-9')ms"
printf 'check process with children\t%ss processor\n' "$(cat "$out/process.txt")"
printf 'tool\tcalls\twall s\tprocessor s\n'
awk -F '\t' '{ n[$1]++; w[$1] += $2; c[$1] += $3 } END { for (t in n) printf "%s\t%d\t%.3f\t%.3f\n", t, n[t], w[t], c[t] }' "$out/calls.tsv"
printf 'slowest calls\n'
sort -t "$(printf '\t')" -k2,2nr "$out/calls.tsv" | head -n 5
