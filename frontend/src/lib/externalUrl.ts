import { Browser } from "@wailsio/runtime";

interface WailsRuntimeWindow extends Window {
  chrome?: {
    webview?: {
      postMessage?: unknown;
    };
  };
  webkit?: {
    messageHandlers?: {
      external?: {
        postMessage?: unknown;
      };
    };
  };
  wails?: {
    invoke?: unknown;
  };
  _wails?: {
    environment?: {
      OS?: string;
    };
  };
}

function isNativeWailsWebView(): boolean {
  if (typeof window === "undefined") return false;
  const w = window as WailsRuntimeWindow;
  return Boolean(
    w.chrome?.webview?.postMessage ||
      w.webkit?.messageHandlers?.external?.postMessage ||
      w.wails?.invoke ||
      w._wails?.environment?.OS,
  );
}

export async function openExternalUrl(rawUrl: string): Promise<void> {
  const parsed = new URL(rawUrl);
  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    throw new Error(`Unsupported external URL protocol: ${parsed.protocol}`);
  }

  const safeUrl = parsed.toString();
  if (isNativeWailsWebView()) {
    try {
      await Browser.OpenURL(safeUrl);
      return;
    } catch {
      // Fallback to browser window.open if native runtime transport is unavailable
    }
  }

  const popup = window.open(safeUrl, "_blank", "noopener,noreferrer");
  if (!popup && !isNativeWailsWebView()) {
    throw new Error(`Browser blocked opening ${safeUrl}`);
  }
}
