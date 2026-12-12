LRU-кеш: `New(capacity int) *Cache`.

- `Get(key string) (int, bool)` робить ключ найсвіжішим.
- `Put(key string, v int)` додає або оновлює і теж освіжає.
- Понад місткість витісняється найдавніше використаний ключ.
- `Len() int`; за `capacity <= 0` нічого не зберігається.
