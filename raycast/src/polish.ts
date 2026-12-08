import { Clipboard, closeMainWindow, getPreferenceValues, getSelectedText, showToast, Toast } from "@raycast/api";
import { formatArgs, resolveTotonoiPath, runTotonoi } from "./totonoi";

interface Preferences {
  totonoiPath: string;
  format: string;
}

async function readSourceText(): Promise<string> {
  try {
    const selected = await getSelectedText();
    if (selected.trim()) {
      return selected;
    }
  } catch {
    // No selection in the frontmost app.
  }
  return (await Clipboard.readText()) ?? "";
}

export default async function Command() {
  const prefs = getPreferenceValues<Preferences>();
  const text = await readSourceText();
  if (!text.trim()) {
    await showToast({
      style: Toast.Style.Failure,
      title: "テキストがありません",
      message: "テキストを選択するか、クリップボードにコピーしてください",
    });
    return;
  }

  try {
    const result = await runTotonoi(resolveTotonoiPath(prefs.totonoiPath), text, formatArgs(prefs.format));
    await closeMainWindow();
    await Clipboard.paste(result);
  } catch (error) {
    await showToast({
      style: Toast.Style.Failure,
      title: "整形に失敗しました",
      message: error instanceof Error ? error.message : String(error),
    });
  }
}
