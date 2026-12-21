# machine_report

Turns a machine’s JSON result file into a PDF report (plus graphs and images in a zip).

The deployed app sits on a machine, watches one inbox file, and whenever new JSON is written there it generates a zip in the directory named by that JSON.

This README is for teammates who need to change behaviour as requirements evolve, and for anyone who has to **build a Windows `.exe` and copy it onto a machine**.

## How it works

1. Start `machine_report.exe` (optionally with a path to `config.json`).
2. It reads `config.json` for the company logo, pass/fail images, and the inbox file path.
3. It watches that inbox file (default `inbox/report.json`).
4. When the file contents change and the JSON matches the machine-output schema, it:
   - draws graphs from CSV `dataPath`s
   - copies step images
   - builds a PDF
   - writes `{machine}_{completedAt}.zip` into `reportDirectory` from the JSON  
     The zip contains `report.pdf`, `graphs/`, and `images/`.

Stop the watcher with Ctrl+C.

## What to deploy

Copy these together onto the target PC (same folder is simplest):

| File | Role |
|------|------|
| `machine_report.exe` | The program |
| `config.json` | Logo, pass/fail images, inbox path |
| Logo / pass / fail images | Paths in `config.json` (must be `.png` or `.jpg`) |
| `inbox/` | Folder for the watched JSON file (create it if needed) |

The exe looks for `config.json` in the **current working directory** unless you pass a path:

```text
machine_report.exe
machine_report.exe D:\reports\config.json
```

If you start it from a shortcut, set “Start in” to the folder that contains `config.json` and the image files.

## Building a Windows `.exe`

You do **not** need Go installed on the shop-floor PC. Build on a developer machine, then copy the exe.

### 1. Install Go

1. Download Go **1.24 or newer** from [https://go.dev/dl/](https://go.dev/dl/).
2. Run the installer (Windows AMD64 `.msi` on a typical PC).
3. Open a **new** PowerShell or Command Prompt window and check:

```powershell
go version
```

You should see something like `go version go1.24.0 windows/amd64` (or newer).

### 2. Get this repository

```powershell
cd C:\path\to\machine_report
```

### 3. Build the watcher app

From the repo root:

```powershell
go build -o machine_report.exe ./cmd/machine_report
```

That creates `machine_report.exe` in the current folder. There is no extra install step: it is a single file.

To stamp a version into the PDF header (recommended for deployments):

```powershell
go build -ldflags "-X github.com/markrobsonai/machine_report/internal/version.Number=1.2.3" -o machine_report.exe ./cmd/machine_report
```

Replace `1.2.3` with your release number.

### 4. Check it runs

```powershell
.\machine_report.exe
```

You should see a line like `machine_report: watching inbox/report.json`. Ctrl+C to stop.

If `config.json` or the image paths are wrong, the program prints an error and exits. Image paths must end in `.png` or `.jpg`. JSON mistakes (missing commas, trailing commas) also fail at startup.

## Config (`config.json`)

Schema: [schemas/config.schema.json](schemas/config.schema.json)

```json
{
  "companyLogo": "assets/company_logo.png",
  "passImage": "assets/pass.png",
  "failImage": "assets/fail.png",
  "watchFile": "inbox/report.json"
}
```

This file is meant to be edited by hand on each machine. Extra keys are ignored so older exes still load a newer config.

## Machine JSON (inbox)

Schema: [schemas/machine-output.schema.json](schemas/machine-output.schema.json)

The machine (or another tool) overwrites `watchFile` with a full report document. Important fields:

- `machine` — `AUT` plus four digits, e.g. `AUT0028`
- `machineDescription` — operator-facing name, e.g. `Box Closer A` (PDF table shows `AUT0028 - Box Closer A`)
- `operator`
- `recipe` — `AUT2` plus five digits, e.g. `AUT200001`
- `recipeDescription` — operator-facing name (PDF table shows `AUT200001 - Finish pass v2`)
- `completedAt`, `result`, `reportDirectory`
- `tools` — optional list of `ASX######` tools and cycle counts
- `process.steps` and/or `process.subProcesses`
- Sub-process `layout`: `single` or `double` (PDF columns)
- Step `outputType`: `result_only`, `image`, `table`, or `graph`
- Graph/image steps need `dataPath` (relative to the inbox file’s folder)
- Optional `retries` on a step (one final image/graph is still used)

Times in JSON can be UTC; the PDF shows **UK time** as `Date: 2026-12-18 Time: 21.09.00`.

## Where the code lives

Go packages live under `internal/` (only this module uses them) and `cmd/` (programs you can build).

| Path | What to change |
|------|----------------|
| `cmd/machine_report` | Startup: load config, run the file watcher |
| `cmd/samplepdf` | Builds a fake report into `outputs/` for layout checks |
| `internal/config` | `config.json` loading and validation |
| `internal/watch` | Inbox polling and “new JSON → generate” |
| `internal/report` | JSON report types, PDF layout, zip output |
| `internal/graph` | CSV → graph PNGs |
| `internal/version` | Version string shown in the PDF header |
| `schemas/` | Contracts for config and machine JSON |

Typical requirement changes:

- **New JSON fields** — update `schemas/machine-output.schema.json` and the structs in `internal/report/data.go`, then PDF layout in `internal/report/pdf.go`.
- **PDF look** — `internal/report/pdf.go`.
- **Graph style** — `internal/graph` (already driven by the JSON `format` array).
- **Config keys** — `schemas/config.schema.json` and `internal/config`.

## Local checks while developing

Install Go as above, then from the repo root:

```powershell
go test ./...
```

Generate a sample zip/PDF (writes under `outputs/`, which is gitignored):

```powershell
go run ./cmd/samplepdf
```

The PDF is inside the zip, e.g. `outputs/AUT0099_20261218T210900Z.zip`.

## Go notes (short)

- `go.mod` pins the language version and libraries. After changing imports, run `go test ./...` (that also downloads modules).
- A `package` is one folder of `.go` files. `func Load` in package `config` is called as `config.Load` from elsewhere.
- Tests are files named `*_test.go`. `go test ./internal/config/` runs just that folder.
- You do not commit `machine_report.exe`; `.gitignore` ignores `*.exe`.
