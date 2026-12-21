# Predicate Semantics still WIP

## Paths
- Paths are dot-separated non-empty segments (e.g. `math.value`, `prime.is_prime`).
- Leading, trailing, or consecutive dots (`.a`, `a.`, `a..b`) are invalid.

## Types
Values are explicitly typed: `null`, `bool`, `int` (int64), `float` (float64, finite), `string`, `time` (UTC timestamp), `list` (of Value).
- No implicit coercion between types (e.g. `"42"` != `42`).
- The only cross-type comparison allowed is `int` <-> `float`.
- Any comparison between incompatible types evaluates to `false` (including `ne`).

## Missing vs. Null
- `exists(p)` is `true` iff `p` is present and its value is not `null`.
- If `p` is missing: every `cmp` on `p` evaluates to `false` (including `eq null` and `ne`).
- If `p` is present and `null`:
  - `eq null` -> `true`
  - `ne null` -> `false`
  - any other `cmp` (including `ne` against a non-null value) -> `false`.

## Operators
- `eq`, `ne`: valid for all scalar types (`null`, `bool`, `int`, `float`, `string`, `time`).
- `lt`, `lte`, `gt`, `gte`: valid for `int`, `float`, `string` (lexicographical, case-sensitive), and `time` (instant comparison).
- `in`: RHS must be a `list`. Evaluates to `true` if LHS equals any element using `eq` rules.
- `prefix`: LHS and RHS must be `string`. Case-sensitive prefix match.
- `regex`: LHS and RHS must be `string`. Case-sensitive RE2 match.

## Boolean Combinators
- `true` -> `true`
- `and([])` -> `true`; short-circuits on first `false`.
- `or([])` -> `false`; short-circuits on first `true`.
- `not(e)` -> `!eval(e)`.
- `has_edge(dir, type, where)` -> `true` iff at least one edge matching `dir` (`out`, `in`, `any`) and `type` satisfies `where` (or any edge if `where` is nil).