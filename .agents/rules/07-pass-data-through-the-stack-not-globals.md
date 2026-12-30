# Rule 7: Pass data through the stack, not globals

Parent → child: construct
the child with what it needs (`screen.Push(newDetail(city, s.t))`).
Child → parent: `screen.Pop(result)`. The newly-active parent receives
the value in `OnEnter(result any)` — that's where you rebuild UI that
depends on it. On the initial push `OnEnter` fires with `nil`.
