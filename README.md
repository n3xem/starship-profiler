# starship-profiler

Starship設定プロファイル管理ツール

## 概要

starship-profilerは、Starshipの設定ファイル（starship.toml）のプロファイルを管理し、簡単に切り替えることができるCLIツールです。

## 特徴

- 🚀 **高速**: Go製で高速動作
- 🔧 **シンプル**: Starship専用に特化
- 📁 **簡単管理**: プロファイルの追加・切り替えが簡単
- 🔗 **シンボリックリンク**: 設定ファイルをシンボリックリンクで管理
- ⚡ **即座に反映**: プロファイル切り替え後すぐに新しい設定が適用

## インストール

### ソースからビルド

```bash
git clone <このリポジトリ>
cd starship-profiler
go build -o starship-profiler
```

### バイナリをPATHに追加

```bash
sudo mv starship-profiler /usr/local/bin/
```

## 使い方

### プロファイルの追加

既存のstarship.tomlファイルをプロファイルとして追加：

```bash
starship-profiler add default ~/.config/starship.toml
starship-profiler add minimal /path/to/minimal-starship.toml
starship-profiler add dev ~/configs/dev-starship.toml
```

### プロファイル一覧の表示

```bash
starship-profiler list
```

### プロファイルの切り替え

```bash
starship-profiler switch minimal
```

### 現在のプロファイルを確認

```bash
starship-profiler current
```

## ファイル構成

プロファイルとメタデータは以下の場所に保存されます：

```
~/.config/starship-profiler/
├── profiles/          # プロファイルファイル
│   ├── default.toml
│   ├── minimal.toml
│   └── dev.toml
└── state/             # 現在の状態管理
    └── current
```

## 使用例

### 実際の使用フロー

```bash
# 現在のstarship.tomlをdefaultプロファイルとして保存
starship-profiler add default ~/.config/starship.toml

# ミニマル設定を追加
starship-profiler add minimal ~/configs/minimal-starship.toml

# 開発用設定を追加
starship-profiler add dev ~/configs/dev-starship.toml

# プロファイル一覧を確認
starship-profiler list

# ミニマル設定に切り替え
starship-profiler switch minimal

# 現在の設定を確認
starship-profiler current

# デフォルト設定に戻す
starship-profiler switch default
```

## ライセンス

MIT License