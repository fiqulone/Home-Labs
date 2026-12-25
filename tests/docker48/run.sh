#!/bin/bash
set -euo pipefail
test "$#" = 5 && test "$(id -u)" != 0 || exit 2
src=$(realpath "$(dirname "$0")")
dir=$(mktemp -d "$PWD/docker48.XXXXXXXX")
trap 'rm -rf -- "$dir"' EXIT
cp --sparse=always "$1" "$dir/disk"
cp "$src/guest" "$src/lab.service" "$src/commands" "$src/../vm47/dockerlab" "$dir/"
cp "$4" "$dir/check"
cp "$5" "$dir/guest.tar"
(
 cd "$dir"
 debugfs -w -f commands disk
 tar cf payload check dockerlab guest.tar
)
timeout 1100 qemu-system-x86_64 -no-reboot -cpu qemu64 -smp 1 -m 1100 -kernel "$2" -initrd "$3" -append 'root=/dev/vda rw console=ttyS0 quiet hlvm47 systemd.firstboot=no systemd.mask=apparmor.service systemd.mask=serial-getty@ttyS0.service systemd.mask=systemd-networkd.socket systemd.mask=systemd-networkd.service systemd.mask=systemd-networkd-wait-online.service' -vga none -display none -serial stdio -monitor none -nic none -drive "file=$dir/disk,if=virtio,format=raw" -drive "file=$dir/payload,if=virtio,format=raw,readonly=on" | tee "$dir/results"
grep -q '^DOCKER48-DONE' "$dir/results"
