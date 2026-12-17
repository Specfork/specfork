# Reports

**Status:** Draft · **Prefix:** RPT

## Purpose

Show the financial position at any moment, from the same entries.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ReportRequest | kind, from, to, compare, basis, tracking | enum, date, date, enum, enum, id | yes | kind: profit_loss, balance_sheet, trial_balance, general_ledger, aged_receivables, aged_payables, cash_flow |
| TrackingCategory | id, org, name, options | ids, text, list | no | ≤ 2, for example region, project |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RPT-1 | Profit and loss lists income and expense accounts for a range with totals and net profit; compare adds previous periods or the same range last year. | given income 10,000 and expenses 7,000, when run, then net profit is 3,000 |
| RPT-2 | The balance sheet at a date lists assets, liabilities and equity (including current year earnings); assets equal liabilities plus equity. | given any date, when run, then assets = liabilities + equity |
| RPT-3 | The trial balance at a date lists every account's debit or credit balance, and the totals are equal. | given any date, when run, then total debits = total credits |
| RPT-4 | The general ledger lists every line per account in a range with running balance, and each line links to its source document. | given a line from an invoice, when clicked, then the invoice opens |
| RPT-5 | Aged receivables and payables group open balances by contact into current, 1–30, 31–60, 61–90 and over 90 days overdue. | given an invoice 40 days overdue, when run, then it is in 31–60 |
| RPT-6 | Lines tagged with tracking options can be reported per option (for example profit per project). | given lines tagged Project A, when P&L runs by project, then Project A has its own column |
| RPT-7 | Reports run on accrual or cash basis and export as PDF and CSV. | given cash basis, when P&L runs, then unpaid invoices aren't counted |

## Examples

- 10,000 − 7,000 → 3,000
- balance sheet → assets = liabilities + equity
- 40 days overdue → 31–60
- cash basis → unpaid invoices left out
