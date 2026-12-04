# CNC Machining Center Simulator (Go / Swift / JavaScript)
​Go、Swift、JavaScript の3言語で構成された3軸（X, Y, Z）マシニングセンタ（CNCフライス盤）シミュレーターのサンプル実装です。Gコードの解釈、工具移動（ツールパス）、ワーク（被削材）の切削シミュレーション、3D表示をそれぞれの言語の得意分野に合わせて実装しています。
​構成と各言語の役割
言語 / ファイル 役割 主な技術・アプローチ
JavaScript (index.html) Webブラウザ向け3Dシミュレーター Three.js / WebGL による3D空間描画、ツールパス表示、Gコード入力UI
Go (main.go) ボクセル切削計算エンジン & CLI 3Dボクセル配列による材料除去計算、線形補間、コンソール断面出力
Swift (MachiningSceneView.swift) macOS / iOS 向け3Dアプリ SwiftUI + SceneKit による3Dモデル表示とアクション制御
実行方法
​1. JavaScript（Webブラウザ）
​1. JavaScriptコードを index.html として保存します。
​2. ブラウザ（Chrome, Edge, Safari 等）で index.html を開きます（Three.js は CDN から読み込みます）。
​3. 画面左上のテキストエリアにGコードを入力し、「シミュレーション開始」をクリックします。
​2. Go（CLI）
Goコードを main.go として保存します（Go 1.18 以上推奨）。
ターミナルで以下を実行します。
go run main.go
移動ログと、ワーク上面の切削結果（# = 未切削、 . = 切削済み）が標準出力に表示されます。
3. Swift（macOS / iOS）
​1. Xcode で SwiftUI プロジェクトを作成します。
​2. Swiftコードをビューファイル（例: MachiningSceneView.swift）に追加し、ContentView から呼び出します。
​3. ビルドして実行し、Gコードを入力して「Run CNC」ボタンを押すとエンドミルが移動します。
​注意: NSColor を使用しているため、macOS 向けターゲットでそのまま動作します。iOS / iPadOS でビルドする場合は NSColor を UIColor に置き換えてください。
​対応している主なGコード・機能
​位置決め・直線補間: G00（早送り）、G01（切削送り）
​座標指定: X, Y, Z
​送り速度: F（主にパース・状態保持用）
​今後の拡張アイデア
​円弧補間: G02（時計回り）/ G03（反時計回り）の円弧分割補間
​工具径補正: G41 / G42 によるオフセット計算
​干渉チェック: 早送り（G00）時のワーク衝突検知や主軸・ホルダ干渉判定
​リアルタイム切削メッシュ更新: WebGL / SceneKit 側での削りカス・切削形状の動的反映、または Go バックエンドと WebSocket 連携
​ライセンス
​サンプルコードのため、改変・学習・プロトタイピング用途で自由に利用できます。実機制御に利用する場合は、安全確認や十分な検証を行ってください。
