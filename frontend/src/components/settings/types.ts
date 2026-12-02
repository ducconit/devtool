export type SettingsTabId = "general" | "appearance" | "engine" | "telemetry" | "notifications" | "updates";

export interface SettingsTabItem {
  id: SettingsTabId;
  label: string;
  description: string;
  icon: any;
}

export interface DefaultFontItem {
  id: string;
  label: string;
  value: string;
  font: string;
  tag: string;
  description: string;
}

// 4 default font families: JetBrains Mono, Fira Code, Roboto, Sans-serif
export const defaultFontFamilies: DefaultFontItem[] = [
  {
    id: "jetbrains",
    label: "JetBrains Mono",
    value: "JetBrains Mono",
    font: "'JetBrains Mono', monospace",
    tag: "Khuyên dùng",
    description: "Monospace lập trình cao cấp",
  },
  {
    id: "fira",
    label: "Fira Code",
    value: "Fira Code",
    font: "'Fira Code', monospace",
    tag: "Ligatures",
    description: "Monospace hỗ trợ ký hiệu lập trình",
  },
  {
    id: "roboto",
    label: "Roboto",
    value: "Roboto",
    font: "'Roboto', -apple-system, sans-serif",
    tag: "Sans-serif",
    description: "Sans-serif hiện đại, cân đối",
  },
  {
    id: "sans-serif",
    label: "Sans-serif",
    value: "sans-serif",
    font: "var(--font-sans, 'Plus Jakarta Sans', -apple-system, BlinkMacSystemFont, sans-serif)",
    tag: "Mặc định",
    description: "Sans-serif mặc định hệ thống",
  },
];

export function resolveFontCss(family: string): string {
  if (!family || family === "sans-serif" || family === "default") {
    return "var(--font-sans, 'Plus Jakarta Sans', -apple-system, BlinkMacSystemFont, sans-serif)";
  }
  const matched = defaultFontFamilies.find(
    (f) => f.value.toLowerCase() === family.toLowerCase() || f.id === family.toLowerCase()
  );
  if (matched) {
    return matched.font;
  }
  if (family.includes(",") || family.startsWith("'") || family.startsWith('"')) {
    return family;
  }
  return `'${family}', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif`;
}

export function getDisplayFontName(family: string): string {
  const def = defaultFontFamilies.find(
    (f) => f.value.toLowerCase() === family.toLowerCase() || f.id === family.toLowerCase()
  );
  if (def) return def.label;
  if (!family || family === "default" || family === "sans-serif") return "Sans-serif";
  return family;
}
