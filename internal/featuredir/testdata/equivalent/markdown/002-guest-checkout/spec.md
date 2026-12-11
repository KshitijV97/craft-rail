# Guest checkout

Shoppers can buy without creating an account.

## Acceptance criteria

- `AC-001` (required level: `integration`) Given a cart with one item, when a guest pays by card,
  then an order is created and a receipt email is queued.
- `AC-002` (required level: `unit`) Given an invalid postcode, when the guest submits the address, then the form shows "Enter a valid postcode".
* `AC-003` (required level: `acceptance`) Given a completed guest order, when the guest opens the receipt link, then the order summary is shown.

```markdown
- `AC-999` (required level: `unit`) Inside a code fence, so not a criterion.
```

## Notes

Prose after the criteria is ignored.
