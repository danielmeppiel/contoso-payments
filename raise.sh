# Raise every constant that limits size, in a throwaway checkout. Nothing else changes.
set -e; cd "$1"
sed -i -E '/^class ContractLimits/,/^@dataclass/ { s/^(    (baseline_files|resource_files)): int = .*/\1: int = 10_000_000/; s/^(    [a-z_]*_bytes): int = .*/\1: int = 1 << 40/; s/^(    (attempt|check)_seconds): float = .*/\1: float = 7200/ }' src/apmx/contracts/models.py
sed -i -E 's/^MAX_FILES = .*/MAX_FILES = 10_000_000/; s/^MAX_BYTES = .*/MAX_BYTES = 1 << 40/; s/timeout=60,/timeout=7200,/' src/apmx/contracts/patches.py src/apmx/audit/change.py
sed -i -E 's/timeout=60$/timeout=7200/; s/capture_output=True, check=False, timeout=60/capture_output=True, check=False, timeout=7200/; s/> 10_000:/> 10_000_000:/' src/apmx/audit/change.py
sed -i -E 's/^(MAX_BUNDLE|MAX_FILE) = .*/\1 = 1 << 40/; s/100_000, "Unbounded/10_000_000, "Unbounded/' src/apmx/audit/verifier.py
sed -i -E 's/maximum_bytes: int = 8 \* 1024 \* 1024/maximum_bytes: int = 1 << 40/; s/timeout_seconds: float = 30/timeout_seconds: float = 7200/' src/apmx/contracts/process.py
git diff --stat | tail -1
