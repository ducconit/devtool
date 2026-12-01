import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import tailwindcss from "@tailwindcss/vite";
import wails from "@wailsio/runtime/plugins/vite";
import path from "node:path";
import fs from "node:fs";
import { execSync } from "node:child_process";

// Read version from package.json
const pkg = JSON.parse(
  fs.readFileSync(path.resolve(import.meta.dirname, "./package.json"), "utf-8")
);
const appVersion = `v${pkg.version || "0.1.0"}`;

// Today's build date: YYYY.MM.DD
const now = new Date();
const pad = (n: number) => n.toString().padStart(2, "0");
const buildDate = `${now.getFullYear()}.${pad(now.getMonth() + 1)}.${pad(now.getDate())}`;

// Git commit hash or tree hash
function getBuildHash(): string {
  try {
    return execSync("git rev-parse --short HEAD", {
      stdio: ["ignore", "pipe", "ignore"],
    })
      .toString()
      .trim();
  } catch {
    try {
      return execSync("git write-tree", {
        stdio: ["ignore", "pipe", "ignore"],
      })
        .toString()
        .trim()
        .slice(0, 7);
    } catch {
      return "dev";
    }
  }
}
const buildHash = getBuildHash() || "dev";

// https://vitejs.dev/config/
export default defineConfig({
  define: {
    __APP_VERSION__: JSON.stringify(appVersion),
    __BUILD_DATE__: JSON.stringify(buildDate),
    __BUILD_HASH__: JSON.stringify(buildHash),
  },
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    proxy: {
      "/wails": {
        target: "http://127.0.0.1:9246",
        ws: true,
        changeOrigin: true,
      },
    },
  },
  preview: {
    host: "127.0.0.1",
    port: 4173,
    proxy: {},
  },
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "./src"),
    },
  },
  plugins: [
    vue(),
    tailwindcss(),
    wails("./bindings"),
  ],
});
