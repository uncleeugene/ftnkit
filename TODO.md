# TODO: ftnkit

Other programs of the suite keep their own TODO.

## Open

- **The message base library** (`ftn`, `msgbase`, `sqlitebase`,
  `nodelist` from motoss): could move here, with motoss, moread, monode
  and avocado importing it. A bigger change across all programs; later,
  as its own piece of work (avocado's design, Section 7).

## Done

- `charset`: CHRS `IBMPC` decodes with the reader's DOS codepage (CP866
  in Russian FidoNet), not always CP437. `Resolve` gives writers the
  same rule, so an IBMPC area is written in CP866 too. v0.1.1; moread
  and avocado require it.

- v0.1.0 (2026-12-06): `charset`, `compose` and `mailer` from moread,
  with tests; moread requires it.
