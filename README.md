# gorename

Mac 终端批量重命名工具，用 Go 编写，不需要任何第三方依赖。

程序在终端里一步步问你问题，先显示预览，确认后才真正改名。

## 功能

- 只处理所选文件夹里的文件：**不包括子文件夹**，跳过隐藏文件（如 `.DS_Store`）
- 改名前显示「旧名 → 新名」预览，输入 `y` 才执行
- 保留原来的扩展名（`.jpg`、`.pdf` 等）
- 绝不覆盖已存在的文件
- 改名中途出错时，自动尝试恢复所有原文件名

## 命名格式

| 选项 | 格式 | 例子 |
| --- | --- | --- |
| 1 | 名字_创建日期 | `旅行_2026-12-17.jpg` |
| 2 | 创建日期_名字 | `2026-12-17_旅行.jpg` |
| 3 | 名字_号码 | `旅行_01.jpg` |
| 4 | 只有号码 | `01.jpg` |

日期使用文件的**创建日期**，ISO 格式 `YYYY-MM-DD`。

### 编号规则

- 一律按文件**创建时间先后**编号（同一时间再按文件名排），与文件格式无关
- 格式 3、4：号码位数随文件总数而定，最少 2 位
  - 不超过 99 个文件 → `01`、`02` …
  - 100–999 个文件 → `001`、`002` …
- 格式 1、2：同一天有多个文件时，按创建时间加上 `_1`、`_2`、`_3` …
  - `旅行_2026-12-17_1.pdf`、`旅行_2026-12-17_2.jpg`、`旅行_2026-12-17_3.txt`
  - 那一天只有一个文件时不加号码

## 使用方法

1. 在 Finder 里双击 `gorename`，或在终端运行 `./gorename`
2. 输入文件夹位置（可以直接把文件夹拖进终端窗口）
3. 选择命名格式 1–4
4. 输入名字（格式 4 不需要）
5. 查看预览，输入 `y` 确认

## 编译

需要 Go 1.27 或以上。

Mac 通用版（Apple 芯片 + Intel）：

```sh
mkdir -p dist
GOOS=darwin GOARCH=arm64 go build -o dist/gorename-arm64 .
GOOS=darwin GOARCH=amd64 go build -o dist/gorename-amd64 .
lipo -create -output dist/gorename dist/gorename-arm64 dist/gorename-amd64
rm dist/gorename-arm64 dist/gorename-amd64
```

Windows 版：

```sh
GOOS=windows GOARCH=amd64 go build -o dist/gorename.exe .
```

> 注意：`.exe` 只能在 Windows 上运行。Windows 版会读取 Windows 的文件创建日期，但还没有在 Windows 电脑上实测过。

## 测试

```sh
go test ./...
```

## 文件结构

- `main.go`：终端问答流程
- `rename.go`：扫描文件、生成新名字、执行改名
- `ctime_darwin.go`：读取 Mac 的文件创建日期
- `ctime_windows.go`：读取 Windows 的文件创建日期
- `ctime_other.go`：其他系统用修改日期代替
- `rename_test.go`：测试
