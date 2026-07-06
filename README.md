# mchunk

Splits Markdown documentation into heading-aware chunks and prints one JSON object per line. Byte offsets stay valid against the source file, so retrieval jobs can quote exact ranges.

## What it does

- Walks files and directories for `.md` and `.markdown`.
- Starts a new section at every ATX heading.
- Records the ancestor `heading_path` for each chunk.
- Ignores `#` lines inside fenced code blocks.

## Usage

```
mchunk docs/ --max-chars 1500 > chunks.jsonl
```

## Tests

```
go test ./...
```
