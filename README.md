# SSH Portfolio

Mon portfolio SSH fait en Go et l'écosystème [Charmbracelet](https://charm.sh) accessible via :

```
ssh cv.nacolis.com
```


## Navigation

| Key              | Action             |
| ---------------- | ------------------ |
| `←` / `→`       | Switch tabs        |
| `h` / `l`        | Switch tabs (vim)  |
| `Tab` / `Shift+Tab` | Switch tabs    |
| `1` – `5`       | Jump to section    |
| `q` / `Esc`     | Quit               |


## Stack

| Component   | Library                                                |
| ----------- | ------------------------------------------------------ |
| TUI         | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| Styling     | [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| SSH Server  | [Wish](https://github.com/charmbracelet/wish)          |


## Local Quick Start

```bash
go run ./cmd/server
```
