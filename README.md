# jmerge-cli

Small Go CLI for merging JSONL shards that describe the same entities. It groups records by a key field, keeps the record with the newest timestamp, and writes one sorted JSONL stream.

## Behavior

- Reads one or more newline-delimited JSON files.
- Groups by `id` by default; use `--key` for another field.
- Compares `updated_at` by default; use `--time` for another field.
- Timestamps accept RFC3339 strings or Unix seconds as numbers.
- Missing timestamps sort as the zero time, so the first record wins ties.
- Output is sorted by key and written as JSONL.
- A missing key field stops the run with a file and line error.

## Usage

```sh
go build -o jmerge .
./jmerge parts/*.jsonl --key id --time updated_at > merged.jsonl
```

Example record:

```json
{"id":"acct-7","updated_at":"2024-05-01T10:00:00Z","plan":"free"}
```

Keep the newest record per key:

```sh
./jmerge --key id parts/a.jsonl parts/b.jsonl --out merged.jsonl
```

## Caveats

- The whole input set is held in memory before merging.
- Records without a timestamp are treated as older than dated records.
- Equal timestamps keep the first record seen for that key.

## Tests

```sh
go test ./...
```
