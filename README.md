# 🎨 ascii-art-reverse

## 💡 Description

`ascii-art-reverse` is a CLI tool written in Go that manages ASCII art in two directions:
1. **Rendering**: Converts text into graphic ASCII art with support for colors and specific banners.
2. **Reversing**: Converts a graphic ASCII art file back into normal text through high-efficiency auto-detection of the font used.

---

## 🚀 Usage

### 1. Rendering Art (Normal Mode)
```bash
go run . [OPTION] [STRING] [BANNER]
```
- **Coloring**: Use `--color=<color>` to color a substring or the entire output.
- **Output**: Use `--output=<file.txt>` to save the result to a text file.

### 2. Reversing Art (Reverse Mode)
```bash
go run . --reverse=<fileName>
```
- **Strict Rule**: When using `--reverse`, no other arguments (like banners or strings) can be provided.
- **Auto-Detection**: The tool automatically detects if the file was created using `standard`, `shadow`, or `thinkertoy`.

---

## ✨ Examples

**Color a substring:**
```bash
go run . --color=red "ll" "hello"
```

**Save to a file:**
```bash
go run . --output=test.txt "hello" shadow
```

**Reverse (Auto-detects Thinkertoy):**
```bash
go run . --reverse=chicken.txt
```
-> *Output:* `Hello World!`

---

## 🎨 Supported Colors & Styles

| Basic Colors | Light Colors   | Bright Colors   | Extended Colors |
| ------------ | -------------- | --------------- | --------------- |
| `black`      | `lightred`     | `brightblack`   | `orange`        |
| `red`        | `lightgreen`   | `brightred`     | `purple`        |
| `green`      | `lightyellow`  | `brightgreen`   | `pink`          |
| `yellow`     | `lightblue`    | `brightyellow`  | `gray`          |
| `blue`       | `lightmagenta` | `brightblue`    |                 |
| `magenta`    | `lightcyan`    | `brightmagenta` |                 |
| `cyan`       | `lightwhite`   | `brightcyan`    |                 |
| `white`      |                | `brightwhite`   |                 |

---

## ⚠️ Error Handling & Exit Codes

This tool uses specific exit codes for shell scripting and automation:

- **Exit 0**: Success or displaying help.
- **Exit 1**: Invalid format or strict rule violations (e.g., arguments after `--reverse`).

**Incorrect Reverse Usage:**
```bash
go run . --reverse=art.txt shadow
```
-> *Result:* Error printed and exits with **Status 1**.

---

## 👥 Team Members

- 👑 **Yousif Muhammad** – Team Leader [`@ymuhamma`](https://learn.reboot01.com/git/ymuhamma)
- 🧩 **Hussain Ali** – Team Member [`@hussainali7`](https://learn.reboot01.com/git/hussainali7)
- 🛠️ **Ahmed Alsafseef** – Team Member [`@aalsafse`](https://learn.reboot01.com/git/aalsafse)

---

## 📁 Project Structure

```
ascii-art-reverse/
├── main.go
├── banner/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
├── core/
│   ├── parser.go
│   ├── reverse.go
│   ├── renderer.go
│   └── color.go
├── test.sh
└── README.md
```

---

## ✅ Notes

- **Efficiency**: Uses a short-circuit matching algorithm for fast processing.
- **Compatibility**: Supports Windows (CRLF) and Unix (LF) line endings.
- **Pure Go**: Built using only standard library packages.