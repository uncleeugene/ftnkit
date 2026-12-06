# ftnkit

Go packages shared by the programs of the FidoNet node suite (momail,
motoss, moread, avocado), so that building one never means fetching
another.

- `charset`: FTN message bytes to and from UTF-8 by their FTS-5003 CHRS
  identifiers (CP866, KOI8-R, LATIN-1, ...).
- `compose`: new messages and replies: GoldED-style templates, quoting
  with initials, the kludges (MSGID, REPLY, PID, TZUTC, CHRS), tear line
  and origin.
- `mailer`: a client for momail's API: status, links, toss, call, poll,
  and its event stream.

They come from moread. `compose` still builds on motoss's `ftn` and
`msgbase`; the message base library may move here later, as its own
piece of work.

```sh
go get github.com/uncleeugene/ftnkit
```

MIT licensed.
