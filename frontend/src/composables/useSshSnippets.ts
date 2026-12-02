import { ref, computed } from "vue";
import { GetSetting, SetSetting } from "../../bindings/devtool/internal/bridge/devtoolservice";

export type SshSnippetCategory =
  | "Performance"
  | "CPU & RAM"
  | "Disk I/O"
  | "Network"
  | "System"
  | "Custom";

export interface SshSnippet {
  id: string;
  name: string;
  category: SshSnippetCategory;
  description: string;
  command: string;
  builtin?: boolean;
}

const SNIPPETS_SETTING_KEY = "ssh_terminal_snippets_v1";

export const BUILTIN_SSH_SNIPPETS: SshSnippet[] = [
  {
    id: "builtin-bottleneck-all",
    name: "Tổng quan nghẽn cổ chai (CPU · RAM · Disk I/O)",
    category: "Performance",
    description: "Kiểm tra nhanh uptime, run-queue/iowait/steal (vmstat), RAM/Swap, ổ đĩa và top tiến trình ăn CPU/RAM.",
    command:
      'echo "=== UPTIME & CORES ==="; uptime; nproc; echo "=== VMSTAT (r=CPU queue, b=I/O wait, si/so=Swap, wa=IO%, st=Steal%) ==="; vmstat 1 3; echo "=== MEMORY & SWAP ==="; free -h; echo "=== DISK USAGE ==="; df -hT -x tmpfs -x devtmpfs; echo "=== DISK I/O ==="; (command -v iostat >/dev/null && iostat -xz 1 2 || cat /proc/loadavg); echo "=== TOP CPU ==="; ps aux --sort=-%cpu | head -n 6; echo "=== TOP RAM ==="; ps aux --sort=-%mem | head -n 6',
    builtin: true,
  },
  {
    id: "builtin-cpu-check",
    name: "Kiểm tra CPU, Load & Steal Time",
    category: "CPU & RAM",
    description: "Đo tải CPU từng core (mpstat/vmstat), phát hiện hypervisor steal time (%st) trên VPS và top 10 tiến trình.",
    command:
      'nproc; uptime; (command -v mpstat >/dev/null && mpstat -P ALL 1 3 || vmstat 1 3); ps -eo pid,ppid,comm,%cpu,%mem --sort=-%cpu | head -n 11',
    builtin: true,
  },
  {
    id: "builtin-ram-oom",
    name: "Kiểm tra RAM, Swap & OOM Killer",
    category: "CPU & RAM",
    description: "Xem RAM khả dụng, mức dùng Swap, memory PSI pressure và kiểm tra tiến trình có bị OOM kill không.",
    command:
      'free -h; echo "swappiness=$(cat /proc/sys/vm/swappiness 2>/dev/null)"; ([ -r /proc/pressure/memory ] && echo "=== MEMORY PSI ===" && cat /proc/pressure/memory); ps -eo pid,comm,%mem,rss --sort=-%mem | head -n 11; (dmesg -T 2>/dev/null | grep -i -E "oom|killed process" | tail -n 10 || true)',
    builtin: true,
  },
  {
    id: "builtin-disk-io",
    name: "Kiểm tra nghẽn Disk I/O & Inodes",
    category: "Disk I/O",
    description: "Kiểm tra dung lượng, inodes đầy bất thường, %util/await thiết bị đĩa (iostat) và I/O PSI pressure.",
    command:
      'df -hT -x tmpfs -x devtmpfs; echo "=== INODES ==="; df -i -x tmpfs -x devtmpfs; ([ -r /proc/pressure/io ] && echo "=== IO PSI ===" && cat /proc/pressure/io); (command -v iostat >/dev/null && iostat -xz 1 3 || vmstat -d 1 3)',
    builtin: true,
  },
  {
    id: "builtin-disk-bench",
    name: "Đo tốc độ ghi Disk nhanh (256MB)",
    category: "Disk I/O",
    description: "Benchmark tốc độ ghi tuần tự trực tiếp vào /tmp (tự xóa file tạm ngay sau khi đo).",
    command:
      'dd if=/dev/zero of=/tmp/.devtool_io_test bs=1M count=256 oflag=direct 2>&1; rm -f /tmp/.devtool_io_test',
    builtin: true,
  },
  {
    id: "builtin-net-check",
    name: "Kiểm tra Network Sockets & Ports",
    category: "Network",
    description: "Thống kê tổng số socket TCP/UDP (TIME_WAIT, ESTABLISHED) và các port đang lắng nghe.",
    command:
      'ss -s; echo "=== LISTENING PORTS ==="; (ss -tulnp 2>/dev/null || ss -tuln)',
    builtin: true,
  },
  {
    id: "builtin-systemd-err",
    name: "Dịch vụ lỗi & Systemd Journal",
    category: "System",
    description: "Liệt kê systemd unit đang failed và 20 dòng log lỗi gần nhất.",
    command:
      'systemctl --failed --no-pager; echo "=== RECENT ERRORS ==="; journalctl -p err -n 20 --no-pager',
    builtin: true,
  },
  {
    id: "builtin-docker-stats",
    name: "Tài nguyên Docker Containers",
    category: "System",
    description: "Snapshot CPU%, RAM, Net I/O và Block I/O của các container đang chạy.",
    command:
      'docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}\t{{.NetIO}}\t{{.BlockIO}}"',
    builtin: true,
  },
];

const customSnippets = ref<SshSnippet[]>([]);
const loaded = ref(false);

function parseCustomSnippets(raw: string): SshSnippet[] {
  if (!raw || !raw.trim()) return [];
  try {
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed
      .filter((x): x is SshSnippet => Boolean(x && typeof x.name === "string" && typeof x.command === "string"))
      .map((x) => ({
        id: x.id || `custom_${Date.now().toString(36)}`,
        name: x.name,
        category: (x.category || "Custom") as SshSnippetCategory,
        description: x.description || "",
        command: x.command,
        builtin: false,
      }));
  } catch {
    return [];
  }
}

async function persistCustomSnippets(list: SshSnippet[]) {
  const payload = JSON.stringify(list);
  try {
    localStorage.setItem(SNIPPETS_SETTING_KEY, payload);
  } catch {
    // Ignore storage quota errors
  }
  try {
    await SetSetting(SNIPPETS_SETTING_KEY, payload);
  } catch {
    // Graceful fallback in browser/preview tests
  }
}

export function useSshSnippets() {
  const allSnippets = computed<SshSnippet[]>(() => [
    ...customSnippets.value,
    ...BUILTIN_SSH_SNIPPETS,
  ]);

  async function loadCustomSnippets(force = false) {
    if (loaded.value && !force) return;
    loaded.value = true;
    try {
      const raw = await GetSetting(SNIPPETS_SETTING_KEY);
      if (raw && raw.trim()) {
        customSnippets.value = parseCustomSnippets(raw);
        return;
      }
    } catch {
      // Fall back to localStorage when key does not exist yet or bridge unavailable
    }
    try {
      const localRaw = localStorage.getItem(SNIPPETS_SETTING_KEY) || "";
      customSnippets.value = parseCustomSnippets(localRaw);
    } catch {
      customSnippets.value = [];
    }
  }

  async function addSnippet(input: {
    name: string;
    category: SshSnippetCategory;
    description: string;
    command: string;
  }): Promise<SshSnippet> {
    const created: SshSnippet = {
      id: `custom_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`,
      name: input.name.trim(),
      category: input.category || "Custom",
      description: input.description.trim(),
      command: input.command.trim(),
      builtin: false,
    };
    const next = [created, ...customSnippets.value];
    customSnippets.value = next;
    await persistCustomSnippets(next);
    return created;
  }

  async function deleteSnippet(id: string) {
    const next = customSnippets.value.filter((s) => s.id !== id);
    customSnippets.value = next;
    await persistCustomSnippets(next);
  }

  return {
    customSnippets,
    allSnippets,
    loadCustomSnippets,
    addSnippet,
    deleteSnippet,
  };
}
