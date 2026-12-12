`NewBucket(rate float64, burst int, clock func() time.Time) *Bucket`.

- Відро спочатку повне (`burst` токенів) і поповнюється на `rate` за секунду, не понад `burst`.
- `Allow() bool` забирає один токен, якщо він є.
- Жодних горутин і таймерів; `Allow` безпечний для конкурентних викликів.
