# wol

[English](README.md)

Windows 向けの軽量な Wake-on-LAN (WoL) 送信 CLI ツールです（Go 標準ライブラリのみ・外部依存なし）。  
対象の MAC アドレス・ポート・ブロードキャスト IP・愛称を TOML 設定ファイルに保存し、`wol <愛称>` でマジックパケットを送信できます。

## 主な機能

- 愛称指定でのマジックパケット送信（`wol main-pc`）および未登録 MAC アドレスの直接送信（`wol AA:BB:CC:DD:EE:FF`）
- 複数台への同時送信（`wol main-pc nas`）
- CLI からのターゲット管理（`add` / `list` / `remove` / `config`）
- MAC アドレスの表記ゆれ対応（`AA:BB:CC:DD:EE:FF`、`AA-BB-CC-DD-EE-FF`、`AABBCCDDEEFF`）
- ターゲットごとの UDP ポート・ブロードキャスト IPv4・送信元 NIC（`-i`）設定
- 送信せずに内容確認できる `--dry-run` オプション
- ランタイム不要の単一 `.exe` バイナリ

## ビルド

Go 1.24 以降が必要です。

```powershell
go build -o wol.exe .
```

ビルドした `wol.exe` を `PATH` の通ったディレクトリ（例: `%USERPROFILE%\bin`）に置くと、どこからでも `wol` コマンドが使えます。

## 使い方

### ターゲットの登録 (`add`)

```powershell
# 基本（ポート 9、ブロードキャスト 255.255.255.255）
wol add main-pc AA:BB:CC:DD:EE:FF

# ポート・ブロードキャスト IP・送信元 NIC・説明を指定
wol add nas 11-22-33-44-55-66 -p 7 -b 192.168.1.255 -i Ethernet -d "Home NAS"

# 既存ターゲットの上書き
wol add main-pc AA:BB:CC:DD:EE:FF -b 192.168.1.255 --force
```

> **Windows でのヒント**: WSL / Docker / VPN 等の仮想 NIC がある場合、`255.255.255.255` が意図しないインターフェースに送られることがあります。`-b 192.168.x.255` のようにサブネットのブロードキャスト IP を指定するか、`-i Ethernet` / `-i Wi-Fi` のように送信元 NIC 名を指定してください。

### マジックパケット送信

```powershell
# 愛称を指定して送信
wol main-pc

# 未登録の MAC アドレスを直接指定して送信
wol AA:BB:CC:DD:EE:FF

# 複数台へ同時送信（愛称と MAC アドレスの混在も可能）
wol main-pc nas

# 一時的にポート・ブロードキャスト・送信元 NIC を上書き
wol main-pc -p 7 -b 192.168.1.255 -i Ethernet

# 送信せずに内容だけ確認
wol main-pc --dry-run
```

### 一覧表示 (`list` / `ls`)

```powershell
wol list
```

### 削除 (`remove` / `rm` / `delete`)

```powershell
wol remove main-pc
```

### 設定ファイルの確認 (`config`)

```powershell
wol config
wol config --path
```

## 設定ファイル

デフォルトの保存場所は `%APPDATA%\wol\config.toml` です。  
環境変数 `WOL_CONFIG` または `-c` / `--config <path>` オプションで変更できます。

```toml
# Wake-on-LAN targets configuration

[targets.main-pc]
mac = "AA:BB:CC:DD:EE:FF"
port = 9
broadcast = "192.168.1.255"
interface = "Ethernet"
description = "Desktop PC"

[targets.nas]
mac = "11:22:33:44:55:66"
port = 7
broadcast = "255.255.255.255"
```

## テスト

```powershell
go test -v ./...
```

## ライセンス

[MIT](LICENSE)
