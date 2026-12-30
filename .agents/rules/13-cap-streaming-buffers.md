# Rule 13: Cap streaming buffers

Components that accept open-ended input
(`pkg/logview`) apply a default `MaxLines` cap so an unbounded
producer can't grow memory without limit. When wiring up a streaming
component, decide on an explicit cap if the default isn't right;
only set `-1` (unbounded) when the producer is itself bounded.
