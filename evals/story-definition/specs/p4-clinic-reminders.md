Provisional: agent-drafted, not owner-approved

---

We run a clinic booking web app. It is written in Python with Django and Postgres. It runs as one web process on a PaaS. Clinics in several countries and time zones use it. Owners want SMS reminders for patients.

What exists today:

- Receptionists book patients into slots. Two receptionists sometimes try to book the same slot.
- The app runs nothing in the background today.
- We use two SMS providers, one for Europe and one for the rest of the world. We want to be able to switch providers.
- Providers sometimes time out. They sometimes reject a phone number.
- Staff move many appointments at once when a doctor is ill.

What I want:

1. Each patient gets a reminder 24 hours before their appointment.
2. Each patient gets a second reminder at 08:00 on the day of the appointment, in the clinic's local time.
3. A patient never gets the same reminder twice.
4. When an appointment is moved or cancelled, the patient's reminders match the new situation, including when many are moved at once.
5. Reminders go out through the right provider for the patient's region, and we can change which provider that is.
6. When a provider times out or rejects a number, staff can find out, and patients are not left with a wrong impression of what was sent.
7. Managers can see whether reminders are working.
8. We roll this out clinic by clinic, not to everyone at once.
