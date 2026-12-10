# jcanon

Small Go CLI for canonical JSON: stable key order, normalized numbers, no third-party packages.

## Why

Config and audit exports often contain the same JSON with different key order and number spellings. Diffing those files is noisy. This tool rewrites one document into a predictable form.

## Behavior

- Objects are emitted with keys in lexicographic order.
- Numbers become plain decimal form when practical.
- Trailing fractional zeros are removed.
- Negative zero collapses to `0`.
- Exponent notation is expanded within a bounded range.
- Input must be exactly one JSON value.
- HTML characters are not escaped.

## Usage

```sh
go run . in.json --out out.json
jcanon - --out out.json < in.json
```

Sample input:

```json
{"b":1.2300e2,"a":{"z":-0.0,"y":1e-3}}
```

Output:

```json
{"a":{"y":0.001,"z":0},"b":123}
```

## Caveats

- Exponents beyond +/-1000 are rejected to keep memory bounded.
- Number normalization targets decimal JSON, not arbitrary precision binary floats.
- The CLI accepts one input file per run.

## Tests

```sh
go test ./...
```
