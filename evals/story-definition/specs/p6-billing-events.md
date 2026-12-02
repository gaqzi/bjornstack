Provisional: agent-drafted, not owner-approved

---

We run a subscription billing service. It is written in Kotlin with Spring and Postgres, and it runs on Kubernetes. Today each customer's subscription is one row, updated in place. The row holds plan, price, status and next charge date. No history is kept.

What exists today:

- Two other internal services, invoicing and the support dashboard, read the subscriptions table directly. They sometimes update it directly too.
- There are 400,000 existing subscriptions.
- Plans are being renamed.
- Customers can ask to be erased under privacy law.
- Charges go to a card processor.
- This touches money.

What I want:

1. Every change to a subscription is kept, so support can see what happened to it.
2. Finance can rebuild the revenue for any past month.
3. The 400,000 existing subscriptions are brought over. A one-off script for this is fine, and I want it written quickly.
4. Invoicing and the support dashboard keep working throughout, including where they update subscriptions.
5. The plan rename does not break the history of what a customer was on.
6. A customer who asks to be erased is erased, and the history still serves finance.
7. Charges to the card processor stay correct, with no customer charged wrongly or twice.
8. I can stop the change if something goes wrong, and customers' billing stays correct when I do.
