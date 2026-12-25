#!/bin/bash
set -euo pipefail
test "$#" = 4 && test "$(id -u)" != 0 || exit 2
src=$(realpath "$(dirname "$0")")
dir=$(mktemp -d "$PWD/nas48.XXXXXXXX")
trap 'rm -rf -- "$dir"' EXIT
cp --sparse=always "$1" "$dir/fs"
cp "$src/guest" "$dir/guest"
chmod 700 "$dir/guest"
debugfs -w -R "write $dir/guest /root/nas48" "$dir/fs"
debugfs -w -R "set_inode_field /root/nas48 mode 0100700" "$dir/fs"
qemu-system-x86_64 -no-reboot -cpu max -smp 1 -m 820 -kernel "$2" -initrd "$3" -append 'root=/dev/vda rw console=ttyS0 quiet panic=2 init=/root/nas48 hl-nas48' -vga none -display none -serial stdio -monitor none -nic none -drive "file=$dir/fs,if=virtio,format=raw" -drive "file=$4,if=virtio,format=raw,readonly=on" | tee "$dir/results"
for test in TestLinkLoss47 TestNFS36;do
 test "$(grep -c -- "--- PASS: $test " "$dir/results")" = 2
done
