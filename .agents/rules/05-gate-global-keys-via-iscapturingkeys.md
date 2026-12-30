# Rule 5: Gate global keys via `IsCapturingKeys()`

Return `true` from your
screen's `IsCapturingKeys()` whenever an embedded component owns
input (e.g. `s.list.Filtering()`, a focused filter, a visible modal).
The shell then suppresses `q`, theme-cycle, and esc-pop so those keys
flow to the component instead. Inside `Update`, don't add a parallel
guard — check `Filtering()`/`Focused()` only where *your* screen's
own shortcuts would otherwise collide with input.

A screen using a `focus.Group` (rule 27) usually just delegates:
`return s.focus.IsCapturingKeys()`. Every component that swallows
printables implements `IsCapturingKeys()` itself — true while a text
field is focused or a filter is engaged — so the Group can answer
from whichever one currently holds focus.
