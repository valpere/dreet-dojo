Реалізуйте чергу `int` на кільцевому буфері: `New(capacity int) *Ring`.

- `Push(v int) bool` — `false`, якщо буфер повний.
- `Pop() (int, bool)` — найстаріший елемент; `false`, якщо порожньо.
- `Len() int`.
- `Push` і `Pop` не виділяють пам'ять.
