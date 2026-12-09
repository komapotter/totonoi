/// <reference types="@raycast/api">

/* 🚧 🚧 🚧
 * This file is auto-generated from the extension's manifest.
 * Do not modify manually. Instead, update the `package.json` file.
 * 🚧 🚧 🚧 */

/* eslint-disable @typescript-eslint/ban-types */

type ExtensionPreferences = {
  /** totonoi のパス - totonoi 実行ファイルのパス。Apple Silicon の Homebrew 既定は /opt/homebrew/bin/totonoi */
  "totonoiPath": string,
  /** 出力形式 - totonoi --format に渡す値 */
  "format": "plain" | "structured"
}

/** Preferences accessible in all the extension's commands */
declare type Preferences = ExtensionPreferences

declare namespace Preferences {
  /** Preferences accessible in the `polish` command */
  export type Polish = ExtensionPreferences & {}
  /** Preferences accessible in the `polish-form` command */
  export type PolishForm = ExtensionPreferences & {}
}

declare namespace Arguments {
  /** Arguments passed to the `polish` command */
  export type Polish = {}
  /** Arguments passed to the `polish-form` command */
  export type PolishForm = {}
}

