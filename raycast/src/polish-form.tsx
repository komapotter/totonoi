import { Action, ActionPanel, Clipboard, closeMainWindow, Form, getPreferenceValues, showToast, Toast } from "@raycast/api";
import { formatArgs, resolveTotonoiPath, runTotonoi } from "./totonoi";

interface Preferences {
  totonoiPath: string;
  format: string;
}

interface FormValues {
  text: string;
}

export default function Command() {
  const prefs = getPreferenceValues<Preferences>();

  async function handleSubmit(values: FormValues) {
    const text = (values.text ?? "").trim();
    if (!text) {
      await showToast({
        style: Toast.Style.Failure,
        title: "テキストがありません",
        message: "テキストエリアに入力してください",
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

  return (
    <Form
      actions={
        <ActionPanel>
          <Action.SubmitForm title="整形して貼り付け" onSubmit={handleSubmit} />
        </ActionPanel>
      }
    >
      <Form.TextArea
        id="text"
        title="テキスト"
        placeholder="ここに話すか貼り付けてください（macOS の音声入力: fn を2回）"
      />
    </Form>
  );
}
