import { showLogin } from "./session";
type Volume = {
  ready?: boolean;
  id: string;
  name: string;
  mountId: number;
  usedBytes: number;
  totalBytes: number;
  availableBytes: number;
};
type Port = {
  name: string;
  state: string;
  bytesRecv: number;
  bytesSent: number;
  time: number;
  rxBps?: number;
  txBps?: number;
};
type Snapshot = {
  imageRevision?: number;
  seq: number;
  at: number;
  cpu: { percent: number } | null;
  memory: { usedBytes: number; totalBytes: number } | null;
  temperature: { celsius: number } | null;
  powerW?: number | null;
  powerSource?: string;
  powerParts?: Record<string, number> | null;
  powerWall?: number | null;
  powerBase?: number | null;
  powerEfficiency?: number | null;
  uptimeSec: number | null;
  interfaces: Port[];
  storage?: { volumes: Volume[]; drives?: object[] } | null;
};
type Panel = {
  receive: (ports: Port[]) => void;
  applySystem: (data: object) => void;
};
export function connect(panel: Panel) {
  const stream = new EventSource("/_core/events");
  type ActiveDeploy = {displayName?:string; visitUrl?:string; name:string; containers:number; count:number; native?:boolean; icon?:string};
  let activity: unknown, deployments: ActiveDeploy[] | undefined;
  let refreshID = 0;
  async function refresh() {
    const id = ++refreshID;
    const read = async (path: string) => {
      try {
        const r = await fetch("/_core/deployments/" + path);
        return r.ok ? await r.json() : undefined;
      } catch {
        return undefined;
      }
    };
    const [recent, active] = await Promise.all([read("history"), read("active")]);
    if (id !== refreshID) return;
    activity = recent;
    deployments = active;
  }
  stream.onopen = refresh;
  window.addEventListener("refreshDeploy", refresh);
  let storage: Snapshot["storage"];
  let revision = 0;
  function update(event: MessageEvent) {
    const data: Snapshot = JSON.parse(event.data);
    if (data.imageRevision && revision !== data.imageRevision) {
      revision = data.imageRevision;
      window.dispatchEvent(new Event("hl-images"));
    }
    if ("storage" in data) storage = data.storage;
    const volumes = storage?.volumes
      .filter((v) => v.ready !== false)
      .map((v) => ({
        ...v,
        path: v.id === "home" ? "/" : "/" + v.id,
        folder: v.id === "home" ? "/HOME" : "/" + v.id,
        used: v.usedBytes,
        total: v.totalBytes,
        available: v.availableBytes,
      }));
    panel.receive(data.interfaces);
    panel.applySystem({
      activity,
      deployments,
      cpu: data.cpu?.percent,
      memory: data.memory?.usedBytes,
      ram: data.memory?.totalBytes,
      temperature: data.temperature?.celsius,
      power: typeof data.powerW === "number" ? data.powerW : undefined,
      powerSource: data.powerSource,
      powerParts: data.powerParts || undefined,
      powerWall: typeof data.powerWall === "number" ? data.powerWall : undefined,
      powerBase: typeof data.powerBase === "number" ? data.powerBase : undefined,
      powerEfficiency: typeof data.powerEfficiency === "number" ? data.powerEfficiency : undefined,
      uptime: data.uptimeSec,
      serverTime: data.at,
      disks: volumes?.length
        ? [
            ...(storage?.drives || []),
            ...volumes.map((v) => ({
              name: v.id === "home" ? "HOME" : v.name,
              type: "Volume",
              virtual: true,
              partitions: [{ ...v, path: v.folder }],
              volumes: [v],
            })),
          ]
        : storage?.drives || [],
      diskError: volumes?.length ? "" : "Volume HOME tidak tersedia",
    });
  }
  stream.addEventListener("snapshot", update);
  stream.addEventListener("metrics", update);
  stream.onerror = async () => {
    document.getElementById("mode")!.textContent = "Data lama";
    try {
      const r = await fetch("/_core/session");
      if (r.status === 401 || r.status === 503) {
        stream.close();
        showLogin();
      } else if (r.ok && stream.readyState === EventSource.CLOSED)
        location.reload();
    } catch {}
  };
  window.addEventListener("pagehide", () => {
    stream.close();
    window.removeEventListener("refreshDeploy", refresh);
  }, { once: true });
}
