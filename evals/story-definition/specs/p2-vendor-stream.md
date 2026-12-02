Provisional: agent-drafted, not owner-approved

---

# Feature request: supplier price and stock feed

We buy parts from a supplier, Northwind Components. They now offer a continuous feed of price and stock changes. Today we load their catalogue by hand once a week, so our customers see stale prices. I want the feed in our product.

What we already run: a Go service on Postgres, deployed on Kubernetes. It has a public HTTP API, v1, that outside customers already call. It also has an internal staff web tool. We have never used the vendor's delivery method. They deliver through a hosted queue that they run. Messages are deleted once we acknowledge them, and redelivered if we do not.

Each message says that one part's price or stock changed. It carries the part number, the new unit price in the vendor's currency, the quantity on hand, and two timestamps: when the change happened at the vendor, and when the vendor sent it. The feed never stops. The service can be restarted at any time.

What I want:

1. Every change the vendor sends is recorded exactly once, with none lost and none doubled, across restarts and redelivery.
2. Staff can open any part in the staff web tool and see its current price and stock, plus its history of changes with both vendor timestamps.
3. Staff can search and filter that data, for example "parts that went out of stock today".
4. The vendor's price is turned into the price we charge: vendor price plus our 18 percent margin, rounded to whole cents, in our currency at the daily rate we already hold.
5. Customers can get the charged price and availability of a part through the public API. Existing v1 calls must keep working exactly as they do today.
6. In normal running, a customer never sees a price more than five minutes behind what the vendor sent.
7. If messages arrive late or out of order, each part shows the change with the latest vendor change time.
8. Staff can see how far behind the feed is, and whether it has stopped.

Out of scope: orders, purchasing and any change to how customers log in.
