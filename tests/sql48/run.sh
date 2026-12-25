#!/bin/bash
set -euo pipefail
test "$#" = 4 && test "$(id -u)" != 0 || exit 2
src=$(realpath "$(dirname "$0")")
dir=$(mktemp -d "$PWD/sql48.XXXXXXXX")
trap 'rm -rf -- "$dir"' EXIT
cp --sparse=always "$1" "$dir/fs"
cp "$src/guest" "$dir/guest"
chmod 700 "$dir/guest"
debugfs -w -R "write $dir/guest /root/sql48" "$dir/fs"
debugfs -w -R "set_inode_field /root/sql48 mode 0100700" "$dir/fs"
qemu-system-x86_64 -no-reboot -cpu max -smp 1 -m 1180 -kernel "$2" -initrd "$3" -append 'root=/dev/vda rw console=ttyS0 quiet panic=2 init=/root/sql48 hl-sql48' -vga none -display none -serial stdio -monitor none -nic none -drive "file=$dir/fs,if=virtio,format=raw" -drive "file=$4,if=virtio,format=raw,readonly=on" | tee "$dir/results"
grep -q '^--- PASS: TestLab35SQL ' "$dir/results" && grep -q '^END48' "$dir/results"
