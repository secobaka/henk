# henk

画像アップロードフォームの制約（ファイルサイズ上限・フォーマット指定）に合わせて画像を変換するCLI。

> **henk** は日本語の「**変形**（henkei）」から。画像を変形して制約に収める。

## Install

```bash
go install github.com/secobaka/henk@latest
```

またはソースからビルド:

```bash
git clone https://github.com/secobaka/henk.git
cd henk
go build -o henk .
```

### Prerequisites

- Go 1.26+
- libwebp（WebP形式を使う場合）
  ```bash
  # macOS
  brew install webp
  ```

## Usage

```bash
henk <input> -f <format> [flags]
```

### Flags

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--format` | `-f` | 出力フォーマット (`webp`, `jpeg`, `png`) | **必須** |
| `--max-size` | `-s` | 最大ファイルサイズ (`500kb`, `2mb` など) | なし |
| `--output` | `-o` | 出力ファイルパス | 入力ファイル名 + 新拡張子 |
| `--max-width` | | 最大幅 (px) | なし |
| `--max-height` | | 最大高さ (px) | なし |
| `--quality` | `-q` | 初期品質 1-100 (lossy形式用) | 95 |

### Examples

```bash
# PNG を 2MB以内の WebP に変換
henk photo.png -f webp -s 2mb

# JPEG に変換、500KB以内、幅1920px以下に制限
henk photo.png -f jpeg -s 500kb --max-width 1920

# 出力先を指定
henk photo.jpg -f webp -s 1mb -o avatar.webp

# サイズ制約なし、フォーマット変換のみ
henk screenshot.bmp -f png

# 品質を指定して変換
henk photo.png -f jpeg -q 80
```

### Output

```
photo.png -> photo.webp
  Format:     webp
  Size:       1.85 MB (limit: 2.00 MB)
  Dimensions: 1920x1080
  Quality:    82
```

## How it works

1. 入力画像をデコード（JPEG, PNG, GIF, WebP 対応）
2. `--max-width` / `--max-height` が指定されていればアスペクト比を保ってリサイズ
3. 指定フォーマットでエンコード
4. `--max-size` が指定されている場合:
   - **JPEG / WebP**: 品質パラメータを二分探索で自動調整してサイズ制約内に収める
   - それでも収まらなければ寸法を段階的に縮小（90% → 80% → ... → 10%）して再試行
   - **PNG**: ロスレスのため品質調整不可。寸法縮小で対応。収まらない場合は WebP/JPEG の使用を提案

## Supported formats

| | Input | Output |
|---|---|---|
| JPEG | o | o |
| PNG | o | o |
| WebP | o | o |
| GIF | o | - |

## Dependencies

| Package | Role |
|---------|------|
| [spf13/cobra](https://github.com/spf13/cobra) | CLI フレームワーク |
| [chai2010/webp](https://github.com/chai2010/webp) | WebP エンコード/デコード (CGo, libwebp) |
| [disintegration/imaging](https://github.com/disintegration/imaging) | リサイズ (Lanczos) |

## License

MIT
