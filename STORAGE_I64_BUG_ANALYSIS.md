# `storage_i_64_bug_go` Failure Analysis

## 1. Issue Summary
`storage_i_64_bug_go` fails in `drt-rs-sdk` (`basic-features`) while passing in `mx-sdk-rs`:

```text
failures:

---- storage_i_64_bug_go stdout ----

thread 'storage_i_64_bug_go' (1289951) panicked at framework/scenario/src/vm_go_tool.rs:56:9:
drt-go-scenario output:
ERROR: Check state: wrong account storage for account "sc:basic-features":
  for key 0x693634 (str:i64): Want: "456". Have: "0xfe38 (65080)"

2026/12/15 12:15:55 Check state: wrong account storage for account "sc:basic-features":
  for key 0x693634 (str:i64): Want: "456". Have: "0xfe38 (65080)"

note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace


failures:
    storage_i_64_bug_go

test result: FAILED. 113 passed; 1 failed; 3 ignored; 0 measured; 0 filtered out; finished in 3.45s
```

- **Scenario**: `drt/drt-rs-sdk/contracts/feature-tests/basic-features/scenarios/storage_i64_bug.scen.json`
  - `"comment": "acknowledges a VM bug"`
  - Calls `store_i64` with argument `"-456"`.
  - Expects storage key `str:i64` to be `"456"` (positive) due to a historical VM bug.
- **Actual in `drt-go-scenario`**: Stores `0xfe38` (`-456` in two's complement 16-bit / `65080` unsigned).

---

## 2. Backtrace
1. **Test Runner**:
   - `drt-rs-sdk` runs `storage_i_64_bug_go` via `drt-go-scenario` (built from `DharitriCore/drt-go-chain-scenario-cli` at commit `b1e70b399475959f48b9ae52c824ffa34c47d5e9`).
   - `mx-sdk-rs` runs `storage_i_64_bug_go` via `mx-scenario-go` (`v5.1.0`, built from `multiversx/mx-chain-scenario-cli-go`).
2. **Scenario Files**:
   - `drt-rs-sdk` and `mx-sdk-rs` have identical `storage_i64_bug.scen.json` files (aside from `drtsc:` vs `mxsc:`).
3. **VM Dependencies**:
   - `drt-go-chain-scenario-cli/go.mod` depends on:
     - `github.com/DharitriCore/drt-go-chain-vm v0.0.0-20261211073054-25a02ad77738`
   - `mx-chain-scenario-cli-go/go.mod` (`v5.1.0`) depends on:
     - `github.com/multiversx/mx-chain-vm-go v1.5.43`

---

## 3. Root Cause in `vmhost/vmhooks/smallIntOps.go`
Comparing `mx/mx-chain-vm-go/vmhost/vmhooks/smallIntOps.go` (`v1.5.43`) against `drt/drt-go-chain-vm/vmhost/vmhooks/smallIntOps.go`:

In `drt-go-chain-vm/vmhost/vmhooks/smallIntOps.go`, `SmallIntGetSignedArgument` has a `len(arg) <= 8` fast-path with sign-extension:

```go
if len(arg) == 0 {
    return 0
}
if len(arg) <= 8 {
    var u uint64
    if arg[0]&0x80 != 0 {
        u = ^uint64(0)
    }
    for _, b := range arg {
        u = (u << 8) | uint64(b)
    }
    return int64(u)
}
```

`mx-chain-vm-go v1.5.43` does **not** have this fast-path. Because `drt-go-chain-vm` has it, `-456` is decoded with sign-extension and stored as `0xfe38` (`65080` unsigned), whereas `mx-chain-vm-go v1.5.43` exhibits the historical bug expected by `storage_i64_bug.scen.json` and stores `456`.

---

## 4. How to Fix
Depending on whether `drt-go-chain-vm` should preserve the historical bug or keep the fix:

1. **Match `mx-chain-vm-go v1.5.43` (make `storage_i_64_bug_go` pass)**:
   - In `drt/drt-go-chain-vm/vmhost/vmhooks/smallIntOps.go`, remove the `len(arg) <= 8` fast-path in `SmallIntGetSignedArgument` (lines 94–106) and `SmallIntGetUnsignedArgument` (lines 52–58) so it falls back to the `big.NewInt` / `twos.FromBytes` path.
   - Rebuild and reinstall `drt-go-scenario`.

2. **Keep `drt-go-chain-vm`'s current behavior**:
   - Add `#[ignore]` to `storage_i_64_bug_go` in `drt/drt-rs-sdk/contracts/feature-tests/basic-features/tests/basic_features_scenario_go_test.rs` (line 440).

