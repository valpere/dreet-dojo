Уся гра з нуля. Типи як у (1/3): `Point`, `Dir` (`Up, Down, Left, Right`), `Game` з полями `Width, Height, Body, Food, Dir, Over`.

- `NewGame(width, height int, rnd func(n int) int) *Game`: один сегмент у центрі, напрямок `Right`, одразу є їжа.
- Їжа: `free[rnd(len(free))]`, де `free` — вільні клітинки по рядках зверху вниз, зліва направо. Вільних немає — `Food = Point{-1, -1}`.
- `Turn(d Dir)`: розворот на 180° ігнорується, якщо довжина більша за 1.
- `Step() bool`: правила як у (2/3); після з'їденої їжі з'являється нова.
