## Release checklist — <version>

### P0 (blocking)
[ ] 0.1–0.3 landed; schema-compat + migration-check green
[ ] 1.1–1.3 landed; I2, I6, I8 green
[ ] 2.1–2.2 landed; ADR-1/ADR-4 accepted; enrollment-auth + rotation green
[ ] 2.4 landed; ADR-10 accepted; firmware modules compile for named targets

### P1 (required before prod)
[ ] 3.1–3.2 landed; I1, I14 green
[ ] 4.1–4.3 landed; I4, I5, I15 green
[ ] 5.1–5.3 landed; I3, I16, I20 green; ADR-8 accepted
[ ] 5.4 landed; all capability collectors (D1–D4, D6–D9) green
[ ] 6.1–6.2 landed; ADR-5 accepted; relay-failover + operator-authn green
[ ] 6.4 landed; restore-drill passed; rollback N→N-1 verified

### P2 (hardening)
[ ] 6.3, 6.5 landed; I17, I19 green; ADR-7 accepted

### Capability coverage
[ ] D1–D9 each have delivery+collection+mechanism+transport+storage+audit+tests (matrix §5)
[ ] Firmware module set compiles per ADR-10 target

### Decisions
[ ] All 10 ADRs accepted and recorded
[ ] No feature flag in ambiguous state
