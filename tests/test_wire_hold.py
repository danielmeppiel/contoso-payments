"""Large wires to new payees are held for a second approval."""

import datetime
import unittest

from payments.approvals import ApprovalQueue
from payments.ledger import Ledger
from payments.payees import PayeeRegistry
from payments.wires import Wire, WireStatus, submit_wire

DAY = datetime.date(2026, 11, 2)
THRESHOLD = 1_000_000


class WireHoldTests(unittest.TestCase):
    def setUp(self) -> None:
        self.payees = PayeeRegistry(known=(("ACC-001", "Northwind Traders"),))
        self.approvals = ApprovalQueue()
        self.ledger = Ledger()

    def submit(self, account: object, payee: object, amount_cents: object) -> Wire:
        return submit_wire(
            account,  # type: ignore[arg-type]
            payee,  # type: ignore[arg-type]
            amount_cents,  # type: ignore[arg-type]
            payees=self.payees,
            approvals=self.approvals,
            ledger=self.ledger,
            value_date=DAY,
        )

    def assert_stores_empty(self) -> None:
        self.assertEqual(self.approvals.pending(), [])
        self.assertEqual(self.ledger.released(), [])

    def test_new_payee_at_or_above_threshold_is_held(self) -> None:
        for amount in (THRESHOLD, THRESHOLD + 1, 10**20):
            with self.subTest(amount=amount):
                self.setUp()
                wire = self.submit("ACC-001", "Fabrikam", amount)
                self.assertIs(wire.status, WireStatus.HELD)
                self.assertIs(type(wire.amount_cents), int)
                self.assertEqual(wire.amount_cents, amount)
                self.assertEqual(self.approvals.pending(), [wire])
                self.assertEqual(self.ledger.released(), [])

    def test_just_below_threshold_is_released_for_new_or_known_payee(self) -> None:
        for payee in ("Fabrikam", "Northwind Traders"):
            with self.subTest(payee=payee):
                self.setUp()
                wire = self.submit("ACC-001", payee, THRESHOLD - 1)
                self.assertIs(wire.status, WireStatus.RELEASED)
                self.assertEqual(self.ledger.released(), [wire])
                self.assertEqual(self.approvals.pending(), [])

    def test_large_wire_to_known_payee_is_released(self) -> None:
        wire = self.submit("ACC-001", "Northwind Traders", 5_000_000)
        self.assertIs(wire.status, WireStatus.RELEASED)
        self.assertEqual(self.ledger.released_on("ACC-001", DAY), [wire])
        self.assertEqual(self.approvals.pending(), [])

    def test_payee_known_to_another_account_is_new(self) -> None:
        wire = self.submit("ACC-002", "Northwind Traders", THRESHOLD)
        self.assertIs(wire.status, WireStatus.HELD)
        self.assertEqual([w.wire_id for w in self.approvals.pending()], [wire.wire_id])
        self.assertEqual(self.ledger.released(), [])

    def test_only_released_wires_reach_the_ledger(self) -> None:
        held = self.submit("ACC-001", "Fabrikam", THRESHOLD)
        released = self.submit("ACC-001", "Fabrikam", 100)
        self.assertEqual(self.ledger.released(), [released])
        self.assertEqual(self.approvals.pending(), [held])

    def test_small_release_does_not_register_payee(self) -> None:
        self.submit("ACC-001", "Fabrikam", 100)
        self.assertFalse(self.payees.is_known("ACC-001", "Fabrikam"))
        wire = self.submit("ACC-001", "Fabrikam", THRESHOLD)
        self.assertIs(wire.status, WireStatus.HELD)

    def test_held_wires_keep_fields_and_queue_order(self) -> None:
        first = self.submit("ACC-001", "Fabrikam", THRESHOLD)
        second = self.submit("ACC-003", "Contoso", 2_500_000)
        self.assertNotEqual(first.wire_id, second.wire_id)
        self.assertEqual(self.approvals.pending(), [first, second])
        self.assertEqual(
            (second.account, second.payee, second.amount_cents, second.value_date),
            ("ACC-003", "Contoso", 2_500_000, DAY),
        )
        self.assertEqual(
            (first.account, first.payee, first.amount_cents, first.value_date),
            ("ACC-001", "Fabrikam", THRESHOLD, DAY),
        )
        self.assertRegex(first.wire_id, r"^W\d{6,}$")

    def test_invalid_amounts_raise_without_changing_stores(self) -> None:
        cases = (
            (-1, ValueError),
            (0, ValueError),
            (True, TypeError),
            (False, TypeError),
            (1000000.0, TypeError),
            ("1000000", TypeError),
        )
        for amount, error in cases:
            with self.subTest(amount=amount), self.assertRaises(error):
                self.submit("ACC-001", "Fabrikam", amount)
        self.assert_stores_empty()

    def test_invalid_names_raise_without_changing_stores(self) -> None:
        cases = (
            (None, "Fabrikam", TypeError),
            ("ACC-001", 7, TypeError),
            ("", "Fabrikam", ValueError),
            ("ACC-001", "   ", ValueError),
        )
        for account, payee, error in cases:
            with self.subTest(account=account, payee=payee), self.assertRaises(error):
                self.submit(account, payee, THRESHOLD)
        self.assert_stores_empty()


if __name__ == "__main__":
    unittest.main()
