package monitor

import "testing"

func TestDriveMountpoints81(t *testing.T) {
	rows := parseDrives([]byte(`{"blockdevices":[
		{"name":"sda","type":"disk","tran":"sata","size":1000,"rota":false,"children":[
			{"name":"sda1","fstype":"ext4","mountpoints":["/","/mnt/bind","/"],"children":[
				{"name":"vg","fstype":"ext4","mountpoints":["/data"]}
			]},
			{"name":"sda2","fstype":"swap","mountpoint":"[SWAP]"},
			{"name":"sda3","fstype":"xfs","mountpoints":["/data",null]}
		]},
		{"name":"nvme0n1","type":"disk","size":2000,"rota":false,"children":[
			{"name":"nvme0n1p1","fstype":"ext4","mountpoints":[null,"/home"]}
		]}
	]}`))
	if len(rows) != 2 {
		t.Fatal(rows)
	}
	parts := rows[0]["partitions"].([]Object)
	want := []struct{ device, path string }{
		{"sda1", "/"},
		{"sda1", "/mnt/bind"},
		{"sda3", "/data"},
	}
	if len(parts) != len(want) {
		t.Fatalf("partisi %v mau %v", parts, want)
	}
	for i, w := range want {
		if parts[i]["device"] != w.device || parts[i]["path"] != w.path {
			t.Fatalf("partisi[%d] %v mau %v", i, parts[i], w)
		}
	}
	home := rows[1]["partitions"].([]Object)
	if len(home) != 1 || home[0]["path"] != "/home" || home[0]["device"] != "nvme0n1p1" {
		t.Fatal(home)
	}
}
