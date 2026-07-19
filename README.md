# mchunk

Markdown Chunker walks a documentation tree, cuts each file at ATX headings, and prints one JSON object per chunk on its own line. Byte offsets stay valid against the original file, so retrieval and embedding jobs can quote exact source ranges.

## What it does

- Accepts files or directories; directories are walked for `.md` and `.markdown`.
- Every heading starts a section, and each chunk carries its ancestor `heading_path`.
- Sections longer than `--max-chars` split on blank lines first, then on the last newline before the budget.
- `#` lines inside fenced code blocks are ignored.
- Records include `path`, `index`, `start`, `end`, `first_line`, `last_line`, `chars` and the raw `text`.

## Usage

```
go install github.com/rd6456rtjs/mchunk@latest
mchunk docs/ --max-chars 1500 > chunks.jsonl
mchunk notes.md --max-chars 400 --out chunks.jsonl --quiet
```

One record per line:

```json
{"path":"docs/setup.md","index":0,"heading_path":["Setup"],"level":1,"start":0,"end":58,"first_line":1,"last_line":4,"chars":58,"text":"# Setup\n\nInstall ..."}
```

## Caveats

- Setext headings are not detected; use `#` style headings.
- A single paragraph over budget is cut at the nearest newline, so chunks land at or below `--max-chars`.
- Front matter becomes an untitled preamble chunk with an empty heading path.
- Files are read whole into memory; this targets docs trees, not huge logs.

## Tests

```
go test ./...
```
