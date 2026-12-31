# ネットワークノード 実機パネル定義カタログ ガイド

TWSNMP FK では、マップ上のネットワークノードごとに**「標準グリッド表示」**と**「実機パネル表示」**を切り替えられます。  
実機パネル表示は、アプリに組み込まれた標準カタログに加えて、ユーザーが独自の機種定義 JSON や手持ちの実機画像（PNG / JPEG / WebP / SVG）を追加・上書きできる仕組みになっています。

---

## 1. ディレクトリ構成と読み込み優先順位

TWSNMP FK は以下の 2 箇所から機種定義と画像を読み込みます。

1. **組み込みカタログ（標準）**: アプリ本体に同梱（Cisco IOSv / IOSvL2 / Catalyst、Arista vEOS-lab、Yamaha RTX / SWX など）
2. **ユーザー独自カタログ**: データストアフォルダ（`<dspath>`）配下
   - 定義 JSON: `<dspath>/devices/*.json`
   - カスタム画像: `<dspath>/devices/images/<id>.(png|jpg|jpeg|webp|svg)`

### マージルール
- ユーザー定義 JSON に組み込みと同じ `id` がある場合、**ユーザー定義が優先**されます。
- 組み込み機種のまま、`<dspath>/devices/images/<id>.png` だけを配置（または画面から「画像を設定」）すれば、**ポート定義はそのままで実機写真だけ差し替え**できます。
- 画像ファイルが無い機種は、定義 JSON の `style` と `ports` に基づいて統一デザインのベクタ筐体を自動描画します。
- 物理ポート定義に一致しない論理ポート（`Po1`, `Port-Channel1`, サブインターフェース等）は、パネル下部の補助ポートストリップに自動配置されます。

---

## 2. アプリ UI からの登録手順

1. マップ上でネットワークノードを右クリックし、**「編集」**を開きます。
2. **「マップ表示設定」**の「表示モード」を **「実機パネル」** に変更します。
3. 以下のいずれかで機種を設定します：
   - **「自動判別」**ボタンを押す（SNMP / `sysDescr` / ポート数から自動判定）
   - 「機種モデル」プルダウンから手動選択（未指定時は汎用 1U パネルを自動描画）
4. 独自定義や実機画像を追加する場合：
   - **「定義JSONインポート」**: 作成した JSON ファイルを取り込みます（単一オブジェクト・配列どちらも可）。
   - **「画像を設定」**: 選択中の機種 ID に対して PNG / JPEG / WebP / SVG を登録します（幅 1200px 超のラスタ画像は自動リサイズ、SVG は安全化処理が行われます）。
   - **「定義JSONエクスポート」**: 既存機種の JSON をテンプレートとして書き出します。

---

## 3. 機種定義 JSON スキーマ

```json
{
  "schemaVersion": 1,
  "id": "vendor-model-id",
  "vendor": "Cisco",
  "model": "Catalyst 9200L-24P-4G",
  "category": "switch",
  "rackUnits": 1,
  "aspectRatio": 9.8,
  "style": {
    "chassisColor": "#323842",
    "bezelColor": "#1d222a",
    "accentColor": "#38bdf8",
    "rackEars": true,
    "labelText": "C9200L-24P-4G"
  },
  "match": {
    "snmp": {
      "sysObjectIDs": [".1.3.6.1.4.1.9.1.2494"],
      "entPhysicalModelName": ["(?i)^C9200L-24P-4G"],
      "sysDescr": ["(?i)C9200L-24P-4G"],
      "minPorts": 0,
      "maxPorts": 0
    },
    "gnmi": {
      "partNo": ["(?i)^C9200L-24P-4G"]
    },
    "ssh": {
      "command": "show inventory",
      "pattern": "PID:\\s*C9200L-24P-4G"
    }
  },
  "image": {
    "file": ""
  },
  "ports": [
    {
      "id": "gi1/0/1",
      "label": "1",
      "aliases": ["GigabitEthernet1/0/1", "Gi1/0/1"],
      "type": "1000base-t",
      "x": 0.22,
      "y": 0.34,
      "row": "top",
      "coordinatesVerified": true
    }
  ]
}
```

### 主なフィールド説明
- `id`（必須）: 英小文字・数字・`.`・`_`・`-` のみ（最大 64 文字）。ファイル名・画像紐づけのキーになります。
- `aspectRatio`: パネル画像の `幅 / 高さ`（例: 1000×100px の画像なら `10.0`）。
- `ports[].x`, `ports[].y`: パネル左上を `(0.0, 0.0)`、右下を `(1.0, 1.0)` とした各ポート中心の正規化座標。
- `ports[].aliases`: SNMP の `ifName` / `ifDescr` で返ってくるポート名表記ゆれを列挙します。
- `ports[].type`: `1000base-t`, `1000base-x-sfp`, `10gbase-x-sfpp`, `25gbase-x-sfp28`, `console` など。
- `ports[].row`: `"top"` または `"bottom"`（ラベル表示位置の目安）。

---

## 4. AI（Claude / ChatGPT / Gemini 等）で定義ファイルを作成するプロンプト集

Claude Desktop / ChatGPT / Gemini などのマルチモーダル AI を使えば、ダウンロードした実機前面画像やスペックシートから TWSNMP FK 用の定義 JSON を素早く作成できます。

### プロンプト A：ダウンロードした実機画像から定義 JSON を作成する

実機の前面パネル画像（PNG / JPEG / WebP）を AI に添付し、以下のプロンプトをそのまま貼り付けてください。

```text
あなたはネットワーク機器監視ツール「TWSNMP FK」のデバイス定義ファイル作成アシスタントです。
添付したネットワーク機器の前面パネル画像から、TWSNMP FK 用のデバイス定義 JSON を 1 つ生成してください。

## 対象機器の補足情報（分かる範囲で記入）
- メーカー / 型番: （例: Yamaha SWX2310-28G / Cisco C9200L-24P-4G）
- SNMP ifName の命名規則: （例: port1.1〜port1.28 / GigabitEthernet1/0/1〜24）
- sysDescr または sysObjectID（任意）: （例: 不明なら推測可、不明な項目は空配列にしてよい）

## 厳守事項
1. 出力は有効な JSON のみとし、そのまま `<id>.json` として保存できる形式で出力すること。
2. `id` は小文字英数字とハイフンのみ（例: `yamaha-swx2310-28g`）。
3. `aspectRatio` は添付画像の「幅 ÷ 高さ」を小数第2位まで計算して設定すること。
4. 画像の左上を (0.0, 0.0)、右下を (1.0, 1.0) とし、すべての物理ネットワークポートの中心座標 `(x, y)` を 0.000〜1.000 の範囲で正確に計測すること。
   - 2段配列（上段・下段）の場合、上段は `row: "top"`、下段は `row: "bottom"` を設定すること。
   - 同じ列の上下ポートは同じ `x` 座標に揃え、同じ段のポートは同じ `y` 座標に揃えること。
   - ポートグループ間の隙間（例: 12ポートごとの仕切りや、RJ45群とSFP群の間）も画像通りに反映すること。
5. `ports[].type` は `1000base-t`, `1000base-x-sfp`, `10gbase-x-sfpp`, `console` から適切なものを選ぶこと。
6. `ports[].aliases` には SNMP `ifName` / `ifDescr` で一般的に返される表記ゆれ（例: `GigabitEthernet1/0/1`, `Gi1/0/1`）を複数含めること。
7. 出力前に以下を必ずセルフチェックすること：
   - ポート総数が実機画像と一致しているか
   - 左から右へ向かって `x` 座標が単調増加しているか
   - すべての `x`, `y` が 0.0〜1.0 の範囲内か

## 出力 JSON スキーマ
{
  "schemaVersion": 1,
  "id": "vendor-model",
  "vendor": "VendorName",
  "model": "ModelName",
  "category": "switch",
  "rackUnits": 1,
  "aspectRatio": 9.5,
  "style": {
    "chassisColor": "#2b3038",
    "bezelColor": "#1c2026",
    "accentColor": "#0ea5e9",
    "rackEars": true,
    "labelText": "ModelName"
  },
  "match": {
    "snmp": {
      "sysObjectIDs": [],
      "entPhysicalModelName": [],
      "sysDescr": []
    },
    "gnmi": {
      "partNo": []
    },
    "ssh": {
      "command": "",
      "pattern": ""
    }
  },
  "image": {
    "file": ""
  },
  "ports": [
    {
      "id": "gi1/0/1",
      "label": "1",
      "aliases": ["GigabitEthernet1/0/1", "Gi1/0/1"],
      "type": "1000base-t",
      "x": 0.220,
      "y": 0.340,
      "row": "top",
      "coordinatesVerified": false
    }
  ]
}
```

> [!TIP]
> 画像の周囲に大きな白い余白がある場合は、あらかじめ筐体の縁に合わせてトリミングしてから AI に渡すと、`aspectRatio` と `(x, y)` 座標の精度が大幅に向上します。

---

### プロンプト B：画像なしでスペック情報から統一デザイン用 JSON を作成する

実機画像を使わず、TWSNMP FK の統一ベクタ筐体レンダラーで表示したい場合は、スペック情報だけで定義を作成できます。

```text
あなたはネットワーク機器監視ツール「TWSNMP FK」のデバイス定義作成アシスタントです。
以下の機種仕様をもとに、TWSNMP FK の組み込みベクタ筐体レンダラーで綺麗に描画されるデバイス定義 JSON を生成してください。

- メーカー / 型番: （例: Juniper EX2300-24T）
- 形状: （例: 1U ラックマウント / 卓上）
- 物理ポート構成: （例: 1G RJ45 × 24 ポート (2段×12列、6ポートごとに区切り) + 10G SFP+ × 4 ポート (右端 2段×2列)）
- SNMP ポート命名規則: （例: ge-0/0/0〜ge-0/0/23, xe-0/1/0〜xe-0/1/3）

## レイアウト基準
- 左側 x=0.04〜0.18 は電源LEDと型番ラベル領域として空けること。
- 物理ポート群は x=0.20〜0.92 の範囲にバランス良く等間隔配置すること。
- 2段配置の場合、上段は y=0.34 (`row: "top"`)、下段は y=0.70 (`row: "bottom"`) に揃えること。
- 1段配置の場合、y=0.56 (`row: "bottom"`) に揃えること。
- `style.chassisColor` / `bezelColor` / `accentColor` は機種イメージに合うダーク系カラーを設定すること。
- ベンダーロゴは使わず、`style.labelText` には簡潔な型番文字列のみを入れること。

出力は TWSNMP FK スキーマ（schemaVersion: 1）に準拠した有効な JSON のみとしてください。
```

---

### プロンプト C：マップ表示後にズレたポート座標を微調整する

実際に TWSNMP FK で実機画像と重ねて表示した際、LED 位置が少しズレていた場合は、スクリーンショットと現在の JSON を AI に渡して補正できます。

```text
TWSNMP FK で実機画像の上にポート LED を重ねて表示したところ、ポート位置にズレがありました。
添付したスクリーンショットと以下の現在 JSON を見比べて、`ports[].x` と `ports[].y` を補正した完全な JSON を出力してください。

- ズレの傾向（任意）: （例: 全体的に少し右にズレている、下段の y が高すぎる 等）

現在の JSON:
（ここに JSON を貼り付け）
```
