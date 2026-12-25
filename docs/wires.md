# Outgoing wires

## How a wire is submitted

[`submit_wire(account, payee, amount_cents)`](../src/payments/wires.py)
validates the request and returns a `Wire`. Amounts are positive integers in
[cents](../src/payments/money.py), not floating-point dollar values.

- **Held:** A wire for $10,000.00 (`1000000` cents) or more to a new payee
  returns with `WireStatus.HELD`. The same wire is added once to the
  [approval queue](../src/payments/approvals.py) for a second person's
  approval and is not recorded in the [ledger](../src/payments/ledger.py).
- **Released:** A wire to a known payee, or for less than $10,000.00, returns
  with `WireStatus.RELEASED`. The same wire is recorded once in the ledger,
  in release order, and is not added to the approval queue.

The threshold is inclusive: $9,999.99 (`999999` cents) is released even to a
new payee, but $10,000.00 to that payee is held. There is no upper amount
limit; for example, a $50,000.00 wire to a known payee is still released.

Both outcomes keep the existing wire fields and ID sequence. An explicit
`value_date` is kept; if omitted or `None`, the wire uses today's date.
Supply `payees`, `approvals`, or `ledger` as keyword arguments to use your
own services. Omitted arguments and `None` still use the existing defaults.

## Payees

A payee is known only if the exact sending-account and payee pair is in
its [payee registry](../src/payments/payees.py). Registration for another
account does not count. Neither holding nor releasing a wire registers a
payee. A new payee is still new after receiving a wire below the threshold,
unless registered separately.

## Second approval

`ApprovalQueue.pending()` lists held wires in arrival order, oldest first.
Submission only queues a held wire; approving, rejecting, or later releasing
it is outside this flow.

## Input errors

The account, payee, and amount are validated in that order, before routing.
Nonblank names are used as supplied, without trimming or normalization.

| Input | Error |
| --- | --- |
| Amount that is not an exact built-in `int` (including `True`, `False`, `100.0`, `"100"`, and `int` subclasses) | `TypeError` |
| Integer amount of zero or less | `ValueError` |
| Account or payee that is not a string | `TypeError` |
| Empty or whitespace-only account or payee | `ValueError` |

Invalid input creates no wire and leaves both the approval queue and the
ledger unchanged.
