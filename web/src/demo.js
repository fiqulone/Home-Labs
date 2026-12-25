let step = 0;
export function preview(applyPorts) {
  const down = [
    36, 61, 42, 117, 191, 74, 62, 104, 50, 68, 126, 85, 19, 79, 165, 78, 63, 32,
    137, 93, 61, 88, 51, 29,
  ];
  const up = [
    14, 24, 76, 30, 46, 37, 66, 31, 23, 77, 36, 41, 175, 49, 22, 13, 57, 21, 76,
    33, 27, 25, 19, 27,
  ];
  const next = new Map();
  for (const [name, offset, scale] of [
    ["eth0", 0, 1024],
    ["wlan0", 5, 360],
  ]) {
    const history = Array.from({ length: 13 }, (_, i) => {
      const k = (i + step + offset) % down.length;
      return { time: i * 5, down: down[k] * scale, up: up[k] * scale };
    });
    next.set(name, { state: "up", history });
  }
  step++;
  applyPorts(next);
}
const sampleVolume = (id, name, fs, path, used, total) => ({
  id,
  name,
  fs,
  path,
  used: used * 1e9,
  total: total * 1e9,
  available: (total - used) * 1e9,
});
const sampleTime = Math.floor(Date.now() / 1000);
const sampleSystem = {
  activity: [
    { name: "nextcloud", at: sampleTime - 120, ok: true },
    { name: "cloudflare", at: sampleTime - 1080, ok: true },
    { name: "aria2", at: sampleTime - 7200, ok: false },
    { name: "aria2", at: sampleTime - 11400, ok: true },
    { name: "cloudflare", at: sampleTime - 25500, ok: true },
    { name: "nextcloud", at: sampleTime - 41800, ok: true },
    { name: "cloudflare", at: sampleTime - 76500, ok: false },
    { name: "aria2", at: sampleTime - 98600, ok: true },
    { name: "nextcloud", at: sampleTime - 133400, ok: true },
    { name: "cloudflare", at: sampleTime - 173200, ok: true },
    { name: "nextcloud", at: sampleTime - 224000, ok: false },
    { name: "aria2", at: sampleTime - 224900, ok: true },
    { name: "nextcloud", at: sampleTime - 263500, ok: true },
    { name: "cloudflare", at: sampleTime - 272100, ok: true },
    { name: "aria2", at: sampleTime - 301500, ok: false },
  ],
  deployments: [
    { name: "nextcloud", containers: 3 },
    { name: "cloudflare", containers: 1 },
    { name: "aria2", containers: 2 },
  ],
  cpu: 24,
  temperature: 46,
  power: 18.4,
  powerSource: "platform",
  powerParts: { psys: 18.4 },
  powerWall: 21.1,
  powerBase: 0,
  powerEfficiency: 0.87,
  memory: 3.2 * 1024 ** 3,
  ram: 8 * 1024 ** 3,
  uptime: 132120,
  disks: [
    {
      name: "root",
      type: "Sistem",
      volumes: [sampleVolume("root", "HOME", "ext4", "/", 12, 30)],
    },
    {
      name: "sda",
      type: "SSD SATA",
      temperature: 34,
      health: true,
      volumes: [sampleVolume("data", "Arsip", "ext4", "/mnt/disk2", 164, 256)],
    },
    {
      name: "sdb",
      type: "USB",
      volumes: [
        sampleVolume("backup", "Cadangan", "exFAT", "/mnt/usb", 16, 64),
      ],
    },
    { name: "sdc", type: "HDD USB", size: 1e12, volumes: [] },
  ],
};
Object.assign(sampleSystem.disks[0], {
  type: "eMMC",
  name: "mmcblk2",
  model: "eMMC",
  size: 32e9,
  partitions: [
    {
      ...sampleVolume("boot", "BOOT", "vfat", "/boot", 0.15, 0.51),
      device: "mmcblk2p1",
    },
    { ...sampleSystem.disks[0].volumes[0], name: "HOME", device: "mmcblk2p2" },
  ],
});
Object.assign(sampleSystem.disks[1], { model: "SSD SATA", size: 256e9 });
Object.assign(sampleSystem.disks[2], { model: "Flashdisk", size: 64e9 });
sampleSystem.disks[1].volumes[0].device = "sda1";
sampleSystem.disks[2].volumes[0].device = "sdb1";
const examples = {
  root: {
    Dokumen: {
      "Panduan.txt":
        "Selamat datang di Home Labs.\n\nFolder utama berada di /HOME. Pilih Arsip atau Cadangan di kartu Storage untuk melihat volume lain.",
      "Inventaris.csv":
        "Perangkat,Kapasitas\nHOME,30 GB\nSSD,256 GB\nUSB,64 GB",
    },
    Unduhan: {},
    Media: { Foto: {}, Musik: {}, Video: {} },
    Galeri: { Liburan: {} },
    Musik: {},
  },
  data: {
    Arsip: { "Ringkasan.txt": "Berkas arsip di SSD." },
    Proyek: {
      "Home Labs": { "README.md": "# Home Labs\nFolder proyek pada SSD SATA." },
    },
    Foto: { "Desember 2026": {} },
    Video: {},
    "Daftar media.csv": "Nama,Jenis\nAlbum keluarga,Foto\nFilm,Video",
  },
  backup: {
    "Backup harian": { "2026-12-18": { "Status.txt": "Pencadangan selesai." } },
    "Backup mingguan": {},
    "Riwayat.txt": "Contoh isi USB cadangan.",
  },
};
function demoIndex(parts) {
  const paths = parts.join("/");
  if (paths === "mnt")
    return [
      { name: "disk2", target: "data", base: "/mnt/disk2", folder: true },
      { name: "usb", target: "backup", base: "/mnt/usb", folder: true },
    ];
  return [
    { name: "HOME", folder: true, target: "root", base: "/HOME" },
    { name: "mnt", folder: true },
    ...["boot", "dev", "etc", "home", "opt", "root", "sys", "usr", "var"].map(
      (name) => ({
        name,
        locked: true,
        folder: true,
      }),
    ),
  ];
}
export { examples, sampleSystem, demoIndex };
