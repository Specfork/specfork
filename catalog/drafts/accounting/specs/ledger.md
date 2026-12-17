# Ledger

**Status:** Draft · **Prefix:** LED

## Purpose

Record every money movement as a balanced entry in named accounts.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Organisation | team, name, base_currency, fiscal_year_start, country, lock_date | ids, text, text, month-day, text, date | yes | — |
| Account | id, org, code, name, type, tax_default, archived | ids, text, text, enum, id, bool | yes | type: asset, liability, equity, income, expense (with subtypes: bank, receivable, payable, current, fixed…) |
| JournalEntry | id, org, date, reference, narration, source, lines | ids, date, text, text, enum, list | yes | source: manual, invoice, bill, payment, bank, opening |
| JournalLine | entry, account, debit, credit, currency, rate, tax, contact | ids, Money, Money, text, number, id, id | yes | one of debit or credit > 0 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LED-1 | Every journal entry balances: total debits equal total credits in the base currency; an unbalanced entry is refused with the difference. | given debits 100 and credits 90, when saved, then the error is `unbalanced` with 10 |
| LED-2 | A new organisation gets a standard chart of accounts for its country, which can be edited; account codes are unique. | given a new organisation, when created, then income, expense, bank, receivable and payable accounts exist |
| LED-3 | Accounts with entries can be archived but not deleted; archived accounts aren't offered for new entries. | given an account with entries, when deleted, then the error is `account_in_use` |
| LED-4 | Entries dated on or before the lock date can't be created, changed or deleted, except by the owner or accountant role after a warning. | given lock date 31 Dec, when staff edit an entry of 20 Dec, then the error is `period_locked` |
| LED-5 | Foreign-currency lines keep their amount and rate; the base amount = amount × rate, rounded per line, and any rounding difference goes to a rounding account. | given 100 USD at 0.92, when posted, then the base amount is 92.00 EUR |
| LED-6 | Changes to an entry are kept in its history with who, when and the old values. | given an entry edited, when its history opens, then the old lines show |
| LED-7 | Opening balances are entered once per account as of a start date, with the difference to equity. | given opening balances of assets 1,000 and liabilities 400, when saved, then equity gets 600 |
| LED-8 | Year end needs no entries: income and expense accounts start each fiscal year at zero in reports, their result moving to retained earnings. | given a profit of 5,000 last year, when this year's balance sheet loads, then retained earnings include 5,000 |

## Examples

- debit 100, credit 90 → `unbalanced` 10
- 100 USD at 0.92 → 92.00 EUR
- edit before lock date → `period_locked`
- opening 1,000 / 400 → equity 600
