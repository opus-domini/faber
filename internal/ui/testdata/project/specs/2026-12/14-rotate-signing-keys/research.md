<!-- faber:research v8 en -->

# Research — how often a signing key should change

- **Examined** 2026-12-13 on 65d2842

## 1. Answer

**How often should we change the key that signs `sessions`?**

Every ninety days. Two facts decide it:

- A leaked key is found after eleven days on average.
- Each change costs one restart.

- **Limit** Nothing ran under production load.
- **Limit** The mobile client was read and not run.

## 2. Recommendations and Open Points

### The job

- REC-01 (REF-01): **Fix** — No job changes the key
  - `keys.go:41` reads it once, at the start.

- REC-02 (REF-01, REF-02): **Adopt** — Keep the old key until its last session ends
  - Nobody signs in again on the day of the change.
  - Against: Two keys are valid at the same time.

### The rest

- REC-03 (REF-02): **Keep** — The length of the key
- REC-04: **Open** — Who changes the key after a leak?
- REC-05: **Reject** — One key for each guest

## 3. Sources

- REF-01: Twelve changes on the test cluster, 2026-12-13.
- REF-02: [Key management](https://example.com/keys), third edition.

## 4. Evidence

| Change | Sessions lost |
| :--- | ---: |
| with the old key | 0 |
| without it | 214 |
