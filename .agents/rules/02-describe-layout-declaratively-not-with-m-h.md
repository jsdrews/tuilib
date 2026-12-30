# Rule 2: Describe layout declaratively, not with `m.h - N` math

Compose
`layout.VStack` / `HStack` / `ZStack` + `Fixed(n, …)` / `Flex(weight, …)`
and wrap components via `layout.Sized(&c)` or `layout.Bar(&c)` —
both take anything with `SetRect(geom.Rect)`, which every component
satisfies. (`Bar` is `Sized`; the name just documents that a bar
belongs in a `Fixed(1, …)` slot.) Never write `height - 2` to leave
room for a bar — put the bar in a `Fixed(1, …)` sibling.

A rect carries absolute position as well as size, which is what lets
components answer mouse events without any marker injection — see
rule 28.
