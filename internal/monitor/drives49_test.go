package monitor

import "testing"

func TestNestedDrive49(t *testing.T) {
	rows := parseDrives([]byte(`{"blockdevices":[{"name":"nvme0n1","serial":" ABC123 ","type":"disk","size":1000,"rota":false,"children":[{"name":"nvme0n1p1","children":[{"name":"vg","mountpoint":"/HOME","fstype":"ext4"}]}]},{"name":"sda","type":"disk","tran":"usb","size":1000,"rota":"1"},{"name":"zram0","type":"disk","size":200}]}`))
	if len(rows) != 2 || rows[0]["medium"] != "SSD" || rows[0]["serial"] != "ABC123" || rows[1]["medium"] != "HDD" {
		t.Fatal(rows)
	}
	parts := rows[0]["partitions"].([]Object)
	if len(parts) != 1 || parts[0]["path"] != "/HOME" || parts[0]["device"] != "vg" {
		t.Fatal(parts)
	}
}
