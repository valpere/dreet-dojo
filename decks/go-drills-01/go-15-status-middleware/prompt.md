`Status(next http.Handler, report func(code int)) http.Handler`.

- Після обробки кожного запиту викликає `report` зі статусом, який отримав клієнт.
- Без `WriteHeader` це 200; враховується лише перший статус.
- `Write` без `WriteHeader` вже означає 200.
