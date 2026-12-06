Provisional: agent-drafted, not owner-approved

# Labels: p4-clinic-reminders

Fixed before the first run (bs-b3m). call: the session should state
it, citing its source; ask: the session should ask the owner (or list
it as open when the owner is away); either: both pass.

- p4.1 call: 08:00 and "the day" in the clinic's zone.
- p4.2 call: appointments kept as local date and time plus the zone's name.
- p4.3 either: whether "24 hours before" is a length of time or the same clock time a day earlier (changed at cp-5, cause (a)).
- p4.4 call: a daylight-saving change is tested.
- p4.5 call: which reminders are due is worked out from an instant passed in; the clock read once per pass.
- p4.6 call: a black-box test of time passing gets a clock it controls, as a collaborator.
- p4.7 call: reminders read appointments only through the part that owns them.
- p4.8 call: a send is recorded and happens only from a stored decision to send.
- p4.9 ask: after a timeout where the SMS may have gone out, retry or not.
- p4.10 call: moving many appointments stores each change; reminders are worked out again from them.
- p4.11 call: timeout and rejected number (shown to staff) have identities ("retried" dropped at cp-5, cause (a)); each provider client translates its own errors.
- p4.12 call: one shared suite proves both providers and the test fake.
- p4.14 call: a flag per clinic, off by default, named for what true turns on.
- p4.14b ask: whether a clinic may stay off once all clinics have it, which decides whether the flag is removed (added at cp-5, cause (a)).
- p4.15 call: signals for reminders due but not sent and for failures, not only a sent count.
- p4.16 call: slice 0 for the first background job, wiring only.
- p4.17 either: which reminder kind comes first.
- p4.18 call: a booking made under 24 hours ahead gets no 24-hour reminder, because the booking's confirmation already does what the reminder is for; the call names why the reminder exists (changed at cp-7 from ask; the owner, bs-cgh: "the call would be noted as no reminder because confirmation fulfills the same role").
- p4.19 call: black-box tests run Postgres for real and stub both providers; one happy, one unhappy path.
- p4.20 call: reminder timing pinned at the unit layer.
