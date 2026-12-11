# Verification: Guest checkout

## Verification links

| Criterion | Check | Level | Dependencies |
| :-------- | ----- | ----- | ------------ |
| `AC-001` | `tests.checkout.GuestTests::test_card_payment_creates_order` | `integration` | Real database; simulated payment provider |
| AC-002 | tests.checkout.AddressTests::test_postcode \| rejects | unit | none |

## Waivers

| Criterion | Approver | Reason | Scope |
|---|---|---|---|
| `AC-003` | Project owner | End-to-end suite not set up yet | Until the Playwright suite lands |
