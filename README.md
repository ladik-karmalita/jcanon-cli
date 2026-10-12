# jcanon-cli

`jcanon-cli` rewrites JSON into a deterministic form: keys are sorted, numbers are normalized, and formatting is stable. It is useful for diffing DNS zone exports, fixtures, and API snapshots.

## Quick start

```sh
go install github.com/ladik-karmalita/jcanon-cli@latest
jcanon records.json --out records.canonical.json
jcanon - < records.json
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--out` | `-` | Output path; `-` writes to stdout. |
| `--indent` | `2` | Spaces per indent level. |
| `--compact` | `false` | Emit compact JSON. |
| `--check` | `false` | Exit 1 if input is not canonical. |
| `-h`, `--help` | | Print usage. |

`--check` ignores trailing newlines on either side.

## Input and output

Input must contain exactly one JSON value. Example DNS fixture:

```json
{"zone":"example.org","records":[{"name":"www","type":"A","ttl":3600.0,"value":"192.0.2.10"}]}
```

Default output:

```json
{
  "records": [
    {
      "name": "www",
      "ttl": 3600,
      "type": "A",
      "value": "192.0.2.10"
    }
  ],
  "zone": "example.org"
}
```

Numbers lose insignificant zeros and exponent forms; `3600.0` becomes `3600`, and `-0` becomes `0`.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success, or `--check` matched. |
| `1` | `--check` found a difference. |
| `2` | Usage, read, or JSON error. |

## Development

```sh
go test ./...
go vet ./...
```

Only the Go standard library is used; `go.mod` has no external requirements.
